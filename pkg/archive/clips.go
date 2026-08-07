package archive

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func validClipName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 120 || strings.ContainsAny(name, `/\\`) {
		return "", errors.New("clip name must be 1-120 characters and cannot contain a path separator")
	}
	for _, r := range name {
		if r < 32 {
			return "", errors.New("clip name contains a control character")
		}
	}
	return name, nil
}

func clipSlug(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if b.Len() > 0 {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

func (s *Service) CreateClip(ctx context.Context, cameraID, name string, start, end time.Time) (Clip, error) {
	var c Clip
	name, err := validClipName(name)
	if err != nil {
		return c, err
	}
	if !end.After(start) || end.Sub(start) > 6*time.Hour {
		return c, errors.New("clip range must be greater than zero and at most six hours")
	}
	paths, offset, dayID, err := s.segmentPaths(ctx, cameraID, start, end)
	if err != nil {
		return c, err
	}
	id := newID()
	now := time.Now().UTC()
	slug := clipSlug(name)
	if slug == "" {
		slug = "clip"
	}
	rel := filepath.Join(cameraID, now.Format("2006/01"), id+"-"+slug+".mp4")
	c = Clip{ID: id, CameraID: cameraID, Name: name, StartedAt: start, EndedAt: end, Status: "queued", CreatedAt: now}
	_, err = s.db.Exec(ctx, `INSERT INTO clips(id,camera_id,source_day_id,name,started_at,ended_at,relative_path,status,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,'queued',$8)`, id, cameraID, dayID, name, start, end, rel, now)
	if err != nil {
		return c, err
	}
	go s.renderClip(id, rel, paths, offset, end.Sub(start))
	return c, nil
}

func (s *Service) renderClip(id, rel string, paths []string, offset float64, duration time.Duration) {
	ctx, cancel := context.WithTimeout(s.ctx, duration*3+2*time.Minute)
	defer cancel()
	_, _ = s.db.Exec(ctx, `UPDATE clips SET status='processing',error='' WHERE id=$1`, id)
	out := filepath.Join(s.cfg.ClipsDir, rel)
	if err := os.MkdirAll(filepath.Dir(out), 0750); err != nil {
		s.clipFailed(id, err)
		return
	}
	list, err := os.CreateTemp(filepath.Dir(out), ".concat-*.txt")
	if err != nil {
		s.clipFailed(id, err)
		return
	}
	listName := list.Name()
	defer os.Remove(listName)
	for _, relPath := range paths {
		p := filepath.Join(s.cfg.RecordingsDir, relPath)
		if _, err := fmt.Fprintf(list, "file '%s'\n", strings.ReplaceAll(p, "'", "'\\''")); err != nil {
			list.Close()
			s.clipFailed(id, err)
			return
		}
	}
	list.Close()
	tmp := out + ".partial.mp4"
	defer os.Remove(tmp)
	cmd := exec.CommandContext(ctx, s.cfg.FFmpegBinary, "-nostdin", "-hide_banner", "-loglevel", "error", "-f", "concat", "-safe", "0", "-i", listName, "-ss", fmt.Sprintf("%.3f", offset), "-t", fmt.Sprintf("%.3f", duration.Seconds()), "-c", "copy", "-movflags", "+faststart", "-y", tmp)
	if output, err := cmd.CombinedOutput(); err != nil {
		s.clipFailed(id, fmt.Errorf("ffmpeg: %w: %s", err, strings.TrimSpace(string(output))))
		return
	}
	info, err := os.Stat(tmp)
	if err != nil {
		s.clipFailed(id, err)
		return
	}
	if err = os.Rename(tmp, out); err != nil {
		s.clipFailed(id, err)
		return
	}
	_, _ = s.db.Exec(context.Background(), `UPDATE clips SET status='complete',bytes=$2,completed_at=now(),error='' WHERE id=$1`, id, info.Size())
}
func (s *Service) clipFailed(id string, err error) {
	_, _ = s.db.Exec(context.Background(), `UPDATE clips SET status='failed',error=$2 WHERE id=$1`, id, err.Error())
}
func (s *Service) Clips(ctx context.Context, cameraID string) ([]Clip, error) {
	q := `SELECT id,camera_id,name,started_at,ended_at,status,error,bytes,created_at,completed_at FROM clips`
	args := []any{}
	if cameraID != "" {
		q += " WHERE camera_id=$1"
		args = []any{cameraID}
	}
	q += " ORDER BY created_at DESC"
	rows, e := s.db.Query(ctx, q, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var a []Clip
	for rows.Next() {
		var c Clip
		if e = rows.Scan(&c.ID, &c.CameraID, &c.Name, &c.StartedAt, &c.EndedAt, &c.Status, &c.Error, &c.Bytes, &c.CreatedAt, &c.CompletedAt); e != nil {
			return nil, e
		}
		a = append(a, c)
	}
	return a, rows.Err()
}
func (s *Service) ServeClip(w http.ResponseWriter, r *http.Request, id string) {
	s.serveClip(w, r, id, true)
}

func (s *Service) StreamClip(w http.ResponseWriter, r *http.Request, id string) {
	s.serveClip(w, r, id, false)
}

func (s *Service) serveClip(w http.ResponseWriter, r *http.Request, id string, download bool) {
	var rel, name, status string
	e := s.db.QueryRow(r.Context(), `SELECT relative_path,name,status FROM clips WHERE id=$1`, id).Scan(&rel, &name, &status)
	if e != nil || status != "complete" {
		http.NotFound(w, r)
		return
	}
	root, _ := filepath.Abs(s.cfg.ClipsDir)
	p, _ := filepath.Abs(filepath.Join(root, rel))
	if !strings.HasPrefix(p, root+string(os.PathSeparator)) {
		http.Error(w, "invalid clip path", 500)
		return
	}
	f, e := os.Open(p)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, _ := f.Stat()
	w.Header().Set("Content-Type", "video/mp4")
	disposition := "inline"
	if download {
		disposition = "attachment"
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("%s; filename=%q", disposition, clipSlug(name)+".mp4"))
	http.ServeContent(w, r, filepath.Base(p), info.ModTime(), f)
}
func (s *Service) DeleteClip(ctx context.Context, id string) error {
	var rel string
	e := s.db.QueryRow(ctx, `SELECT relative_path FROM clips WHERE id=$1 FOR UPDATE`, id).Scan(&rel)
	if e != nil {
		return e
	}
	root, _ := filepath.Abs(s.cfg.ClipsDir)
	p, _ := filepath.Abs(filepath.Join(root, rel))
	if !strings.HasPrefix(p, root+string(os.PathSeparator)) {
		return errors.New("invalid clip path")
	}
	if e = os.Remove(p); e != nil && !os.IsNotExist(e) {
		return e
	}
	_, e = s.db.Exec(ctx, `DELETE FROM clips WHERE id=$1`, id)
	return e
}

package archive

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func (s *Service) Handler(next http.Handler) http.Handler { return security(next) }
func security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self' https://cdn.jsdelivr.net; media-src 'self' blob:; worker-src blob:; style-src 'self'; script-src 'self' https://cdn.jsdelivr.net")
		next.ServeHTTP(w, r)
	})
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(v)
}
func parts(p string) []string { return strings.Split(strings.Trim(p, "/"), "/") }
func (s *Service) API(w http.ResponseWriter, r *http.Request) {
	p := parts(strings.TrimPrefix(r.URL.Path, "/api/v1/"))
	ctx := r.Context()
	if len(p) == 1 && p[0] == "cameras" && r.Method == "GET" {
		x, e := s.Cameras(ctx)
		respond(w, e, x)
		return
	}
	if len(p) == 1 && p[0] == "settings" {
		if r.Method == "GET" {
			x, e := s.Settings(ctx)
			respond(w, e, x)
			return
		}
		if r.Method == "PATCH" {
			var x Settings
			if e := decode(w, r, &x); e != nil {
				bad(w, e)
				return
			}
			respond(w, s.UpdateSettings(ctx, x), map[string]bool{"ok": true})
			return
		}
	}
	if len(p) == 1 && p[0] == "clips" && r.Method == "GET" {
		x, e := s.Clips(ctx, r.URL.Query().Get("cameraId"))
		respond(w, e, x)
		return
	}
	if len(p) == 1 && p[0] == "clips" && r.Method == "POST" {
		var x struct {
			CameraID  string    `json:"cameraId"`
			Name      string    `json:"name"`
			StartedAt time.Time `json:"startedAt"`
			EndedAt   time.Time `json:"endedAt"`
		}
		if e := decode(w, r, &x); e != nil {
			bad(w, e)
			return
		}
		clip, e := s.CreateClip(ctx, x.CameraID, x.Name, x.StartedAt, x.EndedAt)
		if e != nil {
			bad(w, e)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		writeJSON(w, clip)
		return
	}
	if len(p) == 3 && p[0] == "clips" && p[2] == "download" && r.Method == "GET" {
		s.ServeClip(w, r, p[1])
		return
	}
	if len(p) == 3 && p[0] == "clips" && p[2] == "stream" && r.Method == "GET" {
		s.StreamClip(w, r, p[1])
		return
	}
	if len(p) == 2 && p[0] == "clips" && r.Method == "DELETE" {
		respond(w, s.DeleteClip(ctx, p[1]), map[string]bool{"ok": true})
		return
	}
	if len(p) >= 2 && p[0] == "cameras" {
		cid := p[1]
		if len(p) == 3 && p[2] == "live-status" && r.Method == "GET" {
			x, e := s.LiveStatus(ctx, cid)
			respond(w, e, x)
			return
		}
		if len(p) == 3 && p[2] == "days" && r.Method == "GET" {
			x, e := s.Days(ctx, cid)
			respond(w, e, x)
			return
		}
		if len(p) == 5 && p[2] == "days" && p[4] == "timeline" && r.Method == "GET" {
			x, e := s.Timeline(ctx, cid, p[3])
			respond(w, e, x)
			return
		}
		if len(p) == 5 && p[2] == "days" && p[4] == "favorite" && r.Method == "PATCH" {
			var x struct {
				Favorite bool `json:"favorite"`
			}
			if e := decode(w, r, &x); e != nil {
				bad(w, e)
				return
			}
			respond(w, s.SetFavorite(ctx, cid, p[3], x.Favorite), map[string]bool{"ok": true})
			return
		}
		if len(p) == 3 && p[2] == "live.m3u8" {
			s.playlist(w, r, cid, "", true)
			return
		}
		if len(p) == 5 && p[2] == "days" && strings.HasSuffix(p[4], ".m3u8") {
			s.playlist(w, r, cid, p[3], false)
			return
		}
	}
	if len(p) == 3 && p[0] == "media" && p[1] == "segments" && r.Method == "GET" {
		id, e := strconv.ParseInt(p[2], 10, 64)
		if e != nil {
			bad(w, e)
			return
		}
		s.segment(w, r, id)
		return
	}
	http.NotFound(w, r)
}
func respond(w http.ResponseWriter, e error, v any) {
	if e != nil {
		if e.Error() == "no rows in result set" {
			http.NotFound(w, nil)
		} else {
			bad(w, e)
		}
		return
	}
	writeJSON(w, v)
}
func bad(w http.ResponseWriter, e error) { http.Error(w, e.Error(), http.StatusBadRequest) }
func (s *Service) playlist(w http.ResponseWriter, r *http.Request, cameraID, date string, live bool) {
	type playlistSegment struct {
		ID              int64
		SessionID       string
		StartedAt       time.Time
		DurationSeconds float64
	}
	var q string
	var args []any
	if live {
		status, e := s.LiveStatus(r.Context(), cameraID)
		if e != nil {
			respond(w, e, nil)
			return
		}
		if !status.Online {
			http.Error(w, "camera is offline", http.StatusServiceUnavailable)
			return
		}
		q = `SELECT m.id,m.session_id,m.started_at,m.duration_seconds FROM media_segments m JOIN recording_days d ON d.id=m.day_id WHERE d.camera_id=$1 ORDER BY m.started_at DESC LIMIT 6`
		args = []any{cameraID}
	} else {
		q = `SELECT m.id,m.session_id,m.started_at,m.duration_seconds FROM media_segments m JOIN recording_days d ON d.id=m.day_id WHERE d.camera_id=$1 AND d.local_date=$2 ORDER BY m.started_at`
		args = []any{cameraID, date}
	}
	rows, e := s.db.Query(r.Context(), q, args...)
	if e != nil {
		bad(w, e)
		return
	}
	defer rows.Close()
	var a []playlistSegment
	for rows.Next() {
		var x playlistSegment
		if e = rows.Scan(&x.ID, &x.SessionID, &x.StartedAt, &x.DurationSeconds); e != nil {
			bad(w, e)
			return
		}
		a = append(a, x)
	}
	if live {
		for i, j := 0, len(a)-1; i < j; i, j = i+1, j-1 {
			a[i], a[j] = a[j], a[i]
		}
	}
	if len(a) == 0 {
		http.Error(w, "stream is not ready", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	segmentSeconds := int64(s.cfg.SegmentSeconds)
	if segmentSeconds < 1 {
		segmentSeconds = 1
	}
	mediaSequence := a[0].StartedAt.Unix() / segmentSeconds
	fmt.Fprintf(w, "#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:%d\n#EXT-X-MEDIA-SEQUENCE:%d\n#EXT-X-INDEPENDENT-SEGMENTS\n", segmentSeconds, mediaSequence)
	for i, x := range a {
		if i > 0 {
			previous := a[i-1]
			expected := previous.StartedAt.Add(time.Duration(previous.DurationSeconds * float64(time.Second)))
			if x.SessionID != previous.SessionID || x.StartedAt.Sub(expected) > time.Second {
				fmt.Fprintln(w, "#EXT-X-DISCONTINUITY")
			}
		}
		fmt.Fprintf(w, "#EXT-X-PROGRAM-DATE-TIME:%s\n#EXTINF:%.3f,\n/api/v1/media/segments/%d\n", x.StartedAt.UTC().Format(time.RFC3339Nano), x.DurationSeconds, x.ID)
	}
	if !live {
		fmt.Fprintln(w, "#EXT-X-ENDLIST")
	}
}
func (s *Service) segment(w http.ResponseWriter, r *http.Request, id int64) {
	var rel string
	e := s.db.QueryRow(r.Context(), `SELECT relative_path FROM media_segments WHERE id=$1`, id).Scan(&rel)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	root, _ := filepath.Abs(s.cfg.RecordingsDir)
	p, _ := filepath.Abs(filepath.Join(root, rel))
	if !strings.HasPrefix(p, root+string(os.PathSeparator)) {
		http.Error(w, "invalid media path", 500)
		return
	}
	f, e := os.Open(p)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, _ := f.Stat()
	w.Header().Set("Content-Type", "video/mp2t")
	http.ServeContent(w, r, filepath.Base(p), info.ModTime(), f)
}

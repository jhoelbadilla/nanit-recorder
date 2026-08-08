package archive

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

type Service struct {
	cfg       Config
	db        *pgxpool.Pool
	loc       *time.Location
	ctx       context.Context
	cancel    context.CancelFunc
	mu        sync.Mutex
	recorders map[string]context.CancelFunc
}

func Open(ctx context.Context, cfg Config) (*Service, error) {
	cfg = cfg.withDefaults()
	loc, err := time.LoadLocation(cfg.TimeZone)
	if err != nil {
		return nil, fmt.Errorf("invalid APP_TIME_ZONE: %w", err)
	}
	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err = db.Ping(ctx); err != nil {
		db.Close()
		return nil, err
	}
	s := &Service{cfg: cfg, db: db, loc: loc, recorders: map[string]context.CancelFunc{}}
	s.ctx, s.cancel = context.WithCancel(ctx)
	if err = s.migrate(ctx); err != nil {
		s.Close()
		return nil, err
	}
	// A process cannot have an active recorder before this service instance
	// starts. Close sessions left open by an unclean container shutdown.
	_, _ = s.db.Exec(ctx, `UPDATE recording_sessions SET ended_at=now(),status='disconnected' WHERE status='recording'`)
	if _, err = s.db.Exec(ctx, `INSERT INTO app_settings (id, retention_days, purge_enabled, timezone) VALUES (1,$1,$2,$3) ON CONFLICT (id) DO NOTHING`, cfg.RetentionDays, cfg.PurgeEnabled, cfg.TimeZone); err != nil {
		s.Close()
		return nil, err
	}
	go s.purgeLoop()
	return s, nil
}

func (s *Service) Close() {
	if s == nil {
		return
	}
	s.cancel()
	s.mu.Lock()
	for _, stop := range s.recorders {
		stop()
	}
	s.mu.Unlock()
	s.db.Close()
}

func (s *Service) migrate(ctx context.Context) error {
	_, err := s.db.Exec(ctx, `
CREATE TABLE IF NOT EXISTS cameras (id text PRIMARY KEY, baby_uid text UNIQUE NOT NULL, name text NOT NULL, timezone text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS app_settings (id integer PRIMARY KEY CHECK (id=1), retention_days integer NOT NULL CHECK (retention_days BETWEEN 1 AND 3650), purge_enabled boolean NOT NULL, timezone text NOT NULL, updated_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS recording_days (id bigserial PRIMARY KEY, camera_id text NOT NULL REFERENCES cameras(id) ON DELETE CASCADE, local_date date NOT NULL, favorite boolean NOT NULL DEFAULT false, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), UNIQUE(camera_id,local_date));
CREATE TABLE IF NOT EXISTS recording_sessions (id text PRIMARY KEY, camera_id text NOT NULL REFERENCES cameras(id) ON DELETE CASCADE, started_at timestamptz NOT NULL, ended_at timestamptz, status text NOT NULL);
CREATE TABLE IF NOT EXISTS media_segments (id bigserial PRIMARY KEY, session_id text NOT NULL REFERENCES recording_sessions(id) ON DELETE CASCADE, day_id bigint NOT NULL REFERENCES recording_days(id) ON DELETE CASCADE, started_at timestamptz NOT NULL, duration_seconds double precision NOT NULL, relative_path text UNIQUE NOT NULL, bytes bigint NOT NULL DEFAULT 0);
CREATE INDEX IF NOT EXISTS media_segments_day_started_idx ON media_segments(day_id,started_at);
CREATE TABLE IF NOT EXISTS clips (id text PRIMARY KEY, camera_id text NOT NULL REFERENCES cameras(id) ON DELETE CASCADE, source_day_id bigint REFERENCES recording_days(id) ON DELETE SET NULL, name text NOT NULL, started_at timestamptz NOT NULL, ended_at timestamptz NOT NULL, relative_path text, status text NOT NULL, error text NOT NULL DEFAULT '', bytes bigint NOT NULL DEFAULT 0, created_at timestamptz NOT NULL DEFAULT now(), completed_at timestamptz);
`)
	return err
}

func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func (s *Service) EnsureCamera(ctx context.Context, babyUID, name string) (Camera, error) {
	var c Camera
	err := s.db.QueryRow(ctx, `INSERT INTO cameras(id,baby_uid,name,timezone) VALUES($1,$2,$3,$4) ON CONFLICT(baby_uid) DO UPDATE SET name=EXCLUDED.name, timezone=EXCLUDED.timezone, updated_at=now() RETURNING id,baby_uid,name,timezone`, newID(), babyUID, name, s.loc.String()).Scan(&c.ID, &c.BabyUID, &c.Name, &c.TimeZone)
	return c, err
}
func (s *Service) Cameras(ctx context.Context) ([]Camera, error) {
	rows, e := s.db.Query(ctx, `SELECT id,baby_uid,name,timezone FROM cameras ORDER BY name`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var a []Camera
	for rows.Next() {
		var c Camera
		if e = rows.Scan(&c.ID, &c.BabyUID, &c.Name, &c.TimeZone); e != nil {
			return nil, e
		}
		a = append(a, c)
	}
	return a, rows.Err()
}
func (s *Service) camera(ctx context.Context, id string) (Camera, error) {
	var c Camera
	e := s.db.QueryRow(ctx, `SELECT id,baby_uid,name,timezone FROM cameras WHERE id=$1`, id).Scan(&c.ID, &c.BabyUID, &c.Name, &c.TimeZone)
	return c, e
}

func (s *Service) StartRecorder(c Camera) {
	if !s.cfg.RecordingEnabled {
		return
	}
	s.mu.Lock()
	if _, ok := s.recorders[c.ID]; ok {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(s.ctx)
	s.recorders[c.ID] = cancel
	s.mu.Unlock()
	go s.recordLoop(ctx, c)
}
func (s *Service) recordLoop(ctx context.Context, c Camera) {
	backoff := time.Second
	for ctx.Err() == nil {
		sid := newID()
		dir := filepath.Join(s.cfg.RecordingsDir, c.ID, sid)
		if err := os.MkdirAll(dir, 0750); err != nil {
			log.Error().Err(err).Msg("creating recording directory")
			return
		}
		_, err := s.db.Exec(ctx, `INSERT INTO recording_sessions(id,camera_id,started_at,status) VALUES($1,$2,now(),'recording')`, sid, c.ID)
		if err != nil {
			return
		}
		scanCtx, stopScan := context.WithCancel(ctx)
		go func() {
			ticker := time.NewTicker(2 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-scanCtx.Done():
					return
				case <-ticker.C:
					s.indexDir(context.Background(), c, sid, dir)
				}
			}
		}()
		err = s.runFFmpeg(ctx, c, sid, dir)
		stopScan()
		_, _ = s.db.Exec(context.Background(), `UPDATE recording_sessions SET ended_at=now(),status=$2 WHERE id=$1`, sid, map[bool]string{true: "stopped", false: "disconnected"}[ctx.Err() != nil])
		s.indexDir(context.Background(), c, sid, dir)
		if ctx.Err() != nil {
			return
		}
		log.Warn().Err(err).Str("camera", c.Name).Msg("recorder exited; retrying")
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
}
func (s *Service) runFFmpeg(ctx context.Context, c Camera, sid, dir string) error {
	cmd := exec.CommandContext(ctx, s.cfg.FFmpegBinary, "-nostdin", "-hide_banner", "-loglevel", "warning", "-i", "rtmp://127.0.0.1:1935/local/"+c.BabyUID, "-map", "0:v?", "-map", "0:a?", "-c", "copy", "-f", "hls", "-hls_time", fmt.Sprint(s.cfg.SegmentSeconds), "-hls_list_size", "0", "-hls_flags", "append_list+program_date_time+temp_file", "-strftime", "1", "-hls_segment_filename", filepath.Join(dir, "seg_%Y%m%dT%H%M%S.ts"), filepath.Join(dir, "index.m3u8"))
	cmd.Env = append(os.Environ(), "TZ=UTC")
	return cmd.Run()
}

func (s *Service) indexDir(ctx context.Context, c Camera, sid, dir string) {
	files, _ := filepath.Glob(filepath.Join(dir, "seg_*.ts"))
	for _, p := range files {
		info, e := os.Stat(p)
		if e != nil || info.Size() == 0 {
			continue
		}
		base := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(p), "seg_"), ".ts")
		start, e := time.Parse("20060102T150405", base)
		if e != nil {
			continue
		}
		day := start.In(s.loc).Format("2006-01-02")
		var dayID int64
		e = s.db.QueryRow(ctx, `INSERT INTO recording_days(camera_id,local_date) VALUES($1,$2) ON CONFLICT(camera_id,local_date) DO UPDATE SET updated_at=now() RETURNING id`, c.ID, day).Scan(&dayID)
		if e != nil {
			continue
		}
		rel, _ := filepath.Rel(s.cfg.RecordingsDir, p)
		_, _ = s.db.Exec(ctx, `INSERT INTO media_segments(session_id,day_id,started_at,duration_seconds,relative_path,bytes) SELECT $1,$2,$3,$4,$5,$6 WHERE NOT EXISTS (SELECT 1 FROM media_segments WHERE relative_path=$5) ON CONFLICT(relative_path) DO NOTHING`, sid, dayID, start, float64(s.cfg.SegmentSeconds), rel, info.Size())
	}
}

func (s *Service) Days(ctx context.Context, cameraID string) ([]Day, error) {
	rows, e := s.db.Query(ctx, `SELECT d.local_date::text,d.favorite,COALESCE(sum(m.duration_seconds),0),COALESCE(sum(m.bytes),0) FROM recording_days d LEFT JOIN media_segments m ON m.day_id=d.id WHERE d.camera_id=$1 GROUP BY d.id ORDER BY d.local_date DESC`, cameraID)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var a []Day
	for rows.Next() {
		var d Day
		if e = rows.Scan(&d.Date, &d.Favorite, &d.DurationSeconds, &d.Bytes); e != nil {
			return nil, e
		}
		a = append(a, d)
	}
	return a, rows.Err()
}
func (s *Service) Timeline(ctx context.Context, cameraID, date string) (Timeline, error) {
	dayStart, err := time.ParseInLocation("2006-01-02", date, s.loc)
	if err != nil {
		return Timeline{}, errors.New("date must be YYYY-MM-DD")
	}
	t := Timeline{Date: date, TimeZone: s.loc.String(), DayStart: dayStart, DayEnd: dayStart.AddDate(0, 0, 1)}
	rows, e := s.db.Query(ctx, `SELECT m.id,m.started_at,m.duration_seconds FROM media_segments m JOIN recording_days d ON d.id=m.day_id WHERE d.camera_id=$1 AND d.local_date=$2 ORDER BY m.started_at`, cameraID, date)
	if e != nil {
		return t, e
	}
	defer rows.Close()
	for rows.Next() {
		var x TimelineSegment
		if e = rows.Scan(&x.ID, &x.StartedAt, &x.DurationSeconds); e != nil {
			return t, e
		}
		t.Segments = append(t.Segments, x)
	}
	return t, rows.Err()
}

func (s *Service) LiveStatus(ctx context.Context, cameraID string) (LiveStatus, error) {
	// Ensure unknown camera IDs do not look like an offline known camera.
	if _, err := s.camera(ctx, cameraID); err != nil {
		return LiveStatus{}, err
	}
	var lastSeen *time.Time
	err := s.db.QueryRow(ctx, `SELECT max(m.started_at + m.duration_seconds * interval '1 second') FROM media_segments m JOIN recording_days d ON d.id=m.day_id WHERE d.camera_id=$1`, cameraID).Scan(&lastSeen)
	if err != nil {
		return LiveStatus{}, err
	}
	// A segment is indexed after it closes, so allow several segment lengths for
	// normal indexing and network delay before declaring the camera offline.
	freshness := time.Duration(max(4*s.cfg.SegmentSeconds, 15)) * time.Second
	return LiveStatus{Online: lastSeen != nil && lastSeen.After(time.Now().UTC().Add(-freshness)), LastSeenAt: lastSeen}, nil
}
func (s *Service) SetFavorite(ctx context.Context, cameraID, date string, f bool) error {
	tag, e := s.db.Exec(ctx, `UPDATE recording_days SET favorite=$3,updated_at=now() WHERE camera_id=$1 AND local_date=$2`, cameraID, date, f)
	if e == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return e
}
func (s *Service) Settings(ctx context.Context) (Settings, error) {
	var x Settings
	e := s.db.QueryRow(ctx, `SELECT retention_days,purge_enabled,timezone FROM app_settings WHERE id=1`).Scan(&x.RetentionDays, &x.PurgeEnabled, &x.TimeZone)
	return x, e
}
func (s *Service) UpdateSettings(ctx context.Context, x Settings) error {
	if x.RetentionDays < 1 || x.RetentionDays > 3650 {
		return errors.New("retentionDays must be between 1 and 3650")
	}
	if _, e := time.LoadLocation(x.TimeZone); e != nil {
		return errors.New("invalid timezone")
	}
	_, e := s.db.Exec(ctx, `UPDATE app_settings SET retention_days=$1,purge_enabled=$2,timezone=$3,updated_at=now() WHERE id=1`, x.RetentionDays, x.PurgeEnabled, x.TimeZone)
	return e
}

func (s *Service) segmentPaths(ctx context.Context, cameraID string, start, end time.Time) ([]string, float64, int64, error) {
	rows, e := s.db.Query(ctx, `SELECT m.relative_path,m.started_at,m.duration_seconds,d.id FROM media_segments m JOIN recording_days d ON d.id=m.day_id WHERE d.camera_id=$1 AND m.started_at < $3 AND m.started_at + (m.duration_seconds * interval '1 second') > $2 ORDER BY m.started_at`, cameraID, start, end)
	if e != nil {
		return nil, 0, 0, e
	}
	defer rows.Close()
	var p []string
	var first time.Time
	var day int64
	for rows.Next() {
		var r string
		var st time.Time
		var dur float64
		if e = rows.Scan(&r, &st, &dur, &day); e != nil {
			return nil, 0, 0, e
		}
		if first.IsZero() {
			first = st
		}
		p = append(p, r)
	}
	if len(p) == 0 {
		return nil, 0, 0, errors.New("no recorded video in selected range")
	}
	return p, start.Sub(first).Seconds(), day, rows.Err()
}
func (s *Service) Purge(ctx context.Context) error {
	cfg, e := s.Settings(ctx)
	if e != nil || !cfg.PurgeEnabled {
		return e
	}
	loc, e := time.LoadLocation(cfg.TimeZone)
	if e != nil {
		return e
	}
	cut := time.Now().In(loc).AddDate(0, 0, -cfg.RetentionDays).Format("2006-01-02")
	rows, e := s.db.Query(ctx, `SELECT d.id FROM recording_days d WHERE d.local_date < $1 AND NOT d.favorite`, cut)
	if e != nil {
		return e
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		_ = rows.Scan(&id)
		ids = append(ids, id)
	}
	for _, id := range ids {
		tx, e := s.db.Begin(ctx)
		if e != nil {
			return e
		}
		var fav bool
		e = tx.QueryRow(ctx, `SELECT favorite FROM recording_days WHERE id=$1 FOR UPDATE`, id).Scan(&fav)
		if e != nil || fav {
			tx.Rollback(ctx)
			continue
		}
		rs, e := tx.Query(ctx, `SELECT relative_path FROM media_segments WHERE day_id=$1`, id)
		if e == nil {
			for rs.Next() {
				var r string
				_ = rs.Scan(&r)
				_ = os.Remove(filepath.Join(s.cfg.RecordingsDir, r))
			}
			rs.Close()
		}
		_, e = tx.Exec(ctx, `DELETE FROM recording_days WHERE id=$1`, id)
		if e == nil {
			e = tx.Commit(ctx)
		} else {
			tx.Rollback(ctx)
		}
		if e != nil {
			return e
		}
	}
	return nil
}
func (s *Service) purgeLoop() {
	ticker := time.NewTicker(s.cfg.PurgeInterval)
	defer ticker.Stop()
	_ = s.Purge(s.ctx)
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			_ = s.Purge(s.ctx)
		}
	}
}

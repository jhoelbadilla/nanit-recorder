package archive

import "time"

// Config controls the local archive. Media itself is always stored on disk; the
// database only holds the catalog needed to find it safely.
type Config struct {
	DatabaseURL      string
	RecordingsDir    string
	ClipsDir         string
	TimeZone         string
	RecordingEnabled bool
	SegmentSeconds   int
	RetentionDays    int
	PurgeEnabled     bool
	PurgeInterval    time.Duration
	MinFreeBytes     int64
	FFmpegBinary     string
}

func (c Config) withDefaults() Config {
	if c.TimeZone == "" {
		c.TimeZone = "UTC"
	}
	if c.SegmentSeconds < 2 {
		c.SegmentSeconds = 4
	}
	if c.RetentionDays < 1 {
		c.RetentionDays = 30
	}
	if c.PurgeInterval <= 0 {
		c.PurgeInterval = time.Hour
	}
	if c.FFmpegBinary == "" {
		c.FFmpegBinary = "ffmpeg"
	}
	return c
}

package archive

import "time"

type Camera struct {
	ID       string `json:"id"`
	BabyUID  string `json:"babyUid"`
	Name     string `json:"name"`
	TimeZone string `json:"timeZone"`
}

type Day struct {
	Date            string  `json:"date"`
	Favorite        bool    `json:"favorite"`
	DurationSeconds float64 `json:"durationSeconds"`
	Bytes           int64   `json:"bytes"`
}

type TimelineSegment struct {
	ID              int64     `json:"id"`
	StartedAt       time.Time `json:"startedAt"`
	DurationSeconds float64   `json:"durationSeconds"`
}

type Timeline struct {
	Date     string            `json:"date"`
	TimeZone string            `json:"timeZone"`
	DayStart time.Time         `json:"dayStart"`
	DayEnd   time.Time         `json:"dayEnd"`
	Segments []TimelineSegment `json:"segments"`
}

// LiveStatus reports whether the recorder has received a recent segment. It
// deliberately represents the local archive's view of the stream: an older
// segment is useful history, but is never treated as a live picture.
type LiveStatus struct {
	Online     bool       `json:"online"`
	LastSeenAt *time.Time `json:"lastSeenAt,omitempty"`
}

type Clip struct {
	ID          string     `json:"id"`
	CameraID    string     `json:"cameraId"`
	Name        string     `json:"name"`
	StartedAt   time.Time  `json:"startedAt"`
	EndedAt     time.Time  `json:"endedAt"`
	Status      string     `json:"status"`
	Error       string     `json:"error,omitempty"`
	Bytes       int64      `json:"bytes"`
	CreatedAt   time.Time  `json:"createdAt"`
	CompletedAt *time.Time `json:"completedAt,omitempty"`
}

type Settings struct {
	RetentionDays int    `json:"retentionDays"`
	PurgeEnabled  bool   `json:"purgeEnabled"`
	TimeZone      string `json:"timeZone"`
}

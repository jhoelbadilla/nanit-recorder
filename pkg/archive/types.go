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
	Segments []TimelineSegment `json:"segments"`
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

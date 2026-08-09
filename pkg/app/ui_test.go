package app

import (
	"strings"
	"testing"
)

func TestRecordingPlayerUsesCustomWallClockControls(t *testing.T) {
	required := []string{
		`id="recording-video" playsinline`,
		`id="recording-scrubber"`,
		`id="recording-current-time"`,
		`id="create-clip"`,
		`id="clip-range-start"`,
		`id="clip-range-end"`,
		`id="clip-name"`,
		`id="save-clip"`,
	}
	for _, value := range required {
		if !strings.Contains(dashboardHTML, value) {
			t.Errorf("dashboard is missing %q", value)
		}
	}
	if strings.Contains(dashboardHTML, `id="recording-video" controls`) {
		t.Error("recording video must not use duration-based native controls")
	}
	if !strings.Contains(dashboardJS, "mediaToWall") {
		t.Error("recording controls must map media offsets to recording timestamps")
	}
}

func TestCompletedClipsHaveInlinePlayback(t *testing.T) {
	if !strings.Contains(dashboardJS, `/api/v1/clips/`) || !strings.Contains(dashboardJS, `/stream`) {
		t.Error("completed clips must use the inline clip stream endpoint")
	}
	if !strings.Contains(dashboardJS, `<video controls playsinline preload=metadata`) {
		t.Error("completed clips must render an in-app video player")
	}
}

func TestDashboardShowsAvailabilityInsteadOfStaleVideo(t *testing.T) {
	for _, value := range []string{
		`id="live-offline"`,
		`Camera is offline`,
		`id="recording-gap"`,
		`No data at this time`,
		`id="recording-availability"`,
		`/live-status`,
		`wallToMedia`,
		`wallDuration`,
		`firstRecordedSecond`,
		`pointer-events:none`,
	} {
		if !strings.Contains(dashboardHTML+dashboardCSS+dashboardJS, value) {
			t.Errorf("dashboard is missing availability behavior %q", value)
		}
	}
}

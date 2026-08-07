package main

import (
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"syscall"
	"time"

	"github.com/indiefan/home_assistant_nanit/pkg/app"
	"github.com/indiefan/home_assistant_nanit/pkg/archive"
	"github.com/indiefan/home_assistant_nanit/pkg/mqtt"
	"github.com/indiefan/home_assistant_nanit/pkg/utils"
	"github.com/rs/zerolog/log"
)

func main() {
	initLogger()
	logAppVersion()
	utils.LoadDotEnvFile()
	setLogLevel()

	opts := app.Opts{
		NanitCredentials: app.NanitCredentials{
			Email:        utils.EnvVarStr("NANIT_EMAIL", ""),
			Password:     utils.EnvVarStr("NANIT_PASSWORD", ""),
			RefreshToken: utils.EnvVarStr("NANIT_REFRESH_TOKEN", ""),
		},
		SessionFile:     utils.EnvVarStr("NANIT_SESSION_FILE", "/data/session.json"),
		DataDirectories: ensureDataDirectories(),
		HTTPEnabled:     utils.EnvVarBool("NANIT_HTTP_ENABLED", false),
		HTTPUsername:    utils.EnvVarStr("APP_USERNAME", ""),
		HTTPPassword:    utils.EnvVarStr("APP_PASSWORD", ""),
		EventPolling: app.EventPollingOpts{
			// Event message polling disabled by default
			Enabled: utils.EnvVarBool("NANIT_EVENTS_POLLING", false),
			// 30 second default polling interval
			PollingInterval: utils.EnvVarSeconds("NANIT_EVENTS_POLLING_INTERVAL", 30*time.Second),
			// 300 second (5 min) default message timeout (unseen messages are ignored once they are this old)
			MessageTimeout: utils.EnvVarSeconds("NANIT_EVENTS_MESSAGE_TIMEOUT", 300*time.Second),
		},
	}

	if utils.EnvVarBool("NANIT_RTMP_ENABLED", true) {
		publicAddr := utils.EnvVarReqStr("NANIT_RTMP_ADDR")
		m := regexp.MustCompile("(:[0-9]+)$").FindStringSubmatch(publicAddr)
		if len(m) != 2 {
			log.Fatal().Msg("Invalid NANIT_RTMP_ADDR. Unable to parse port.")
		}

		opts.RTMP = &app.RTMPOpts{
			ListenAddr: m[1],
			PublicAddr: publicAddr,
		}
	}

	if utils.EnvVarBool("NANIT_MQTT_ENABLED", false) {
		opts.MQTT = &mqtt.Opts{
			BrokerURL:   utils.EnvVarReqStr("NANIT_MQTT_BROKER_URL"),
			ClientID:    utils.EnvVarStr("NANIT_MQTT_CLIENT_ID", "nanit"),
			Username:    utils.EnvVarStr("NANIT_MQTT_USERNAME", ""),
			Password:    utils.EnvVarStr("NANIT_MQTT_PASSWORD", ""),
			TopicPrefix: utils.EnvVarStr("NANIT_MQTT_PREFIX", "nanit"),
		}
	}

	if opts.EventPolling.Enabled {
		log.Info().Msgf("Event polling enabled with an interval of %v", opts.EventPolling.PollingInterval)
	}
	if utils.EnvVarBool("NANIT_ARCHIVE_ENABLED", false) {
		dbURL := &url.URL{Scheme: "postgres", User: url.UserPassword(utils.EnvVarReqStr("DATABASE_USER"), utils.EnvVarReqStr("DATABASE_PASSWORD")), Host: fmt.Sprintf("%s:%s", utils.EnvVarReqStr("DATABASE_HOST"), utils.EnvVarStr("DATABASE_PORT", "5432")), Path: utils.EnvVarStr("DATABASE_NAME", "nanit")}
		dbURL.RawQuery = "sslmode=disable"
		segment := utils.EnvVarInt("RECORDING_SEGMENT_SECONDS", 4)
		opts.Archive = &archive.Config{DatabaseURL: dbURL.String(), RecordingsDir: opts.DataDirectories.RecordingsDir, ClipsDir: opts.DataDirectories.ClipsDir, TimeZone: utils.EnvVarStr("APP_TIME_ZONE", "UTC"), RecordingEnabled: utils.EnvVarBool("RECORDING_ENABLED", true), SegmentSeconds: segment, RetentionDays: utils.EnvVarInt("RECORDING_RETENTION_DAYS", 30), PurgeEnabled: utils.EnvVarBool("RECORDING_PURGE_ENABLED", true)}
	}

	interrupt := make(chan os.Signal, 1)
	// Docker stops containers with SIGTERM. Handle it like Ctrl+C so the
	// websocket cleanup can tell the camera to release its streaming slot.
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	instance, err := app.NewApp(opts)
	if err != nil {
		log.Fatal().Err(err).Msg("Unable to start archive service")
	}

	runner := utils.RunWithGracefulCancel(instance.Run)

	<-interrupt
	log.Warn().Msg("Received interrupt signal, terminating")

	waitForCleanup := make(chan struct{}, 1)

	go func() {
		runner.Cancel()
		close(waitForCleanup)
	}()

	select {
	case <-interrupt:
		log.Fatal().Msg("Received another interrupt signal, forcing termination without clean up")
	case <-waitForCleanup:
		log.Info().Msg("Clean exit")
		return
	}
}

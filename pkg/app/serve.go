package app

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/indiefan/home_assistant_nanit/pkg/archive"
	"github.com/indiefan/home_assistant_nanit/pkg/baby"
	"github.com/rs/zerolog/log"
)

const sessionCookieName = "nanit_archive_session"

type sessionClaims struct {
	Username string
	Expires  int64
	CSRF     string
}

func serve(_ []baby.Baby, _ DataDirectories, ar *archive.Service, username, password string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("/login", login(username, password))
	mux.HandleFunc("/logout", logout)
	mux.HandleFunc("/assets/app.css", static("text/css; charset=utf-8", layoutFixedDashboardCSS()))
	mux.HandleFunc("/assets/app.js", static("application/javascript; charset=utf-8", liveResilientDashboardJS()))
	if ar != nil {
		mux.HandleFunc("/api/v1/csrf", func(w http.ResponseWriter, r *http.Request) {
			claims, ok := claimsFromRequest(r, password)
			if !ok {
				http.Error(w, "authentication required", http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"token":%q}`, claims.CSRF)
		})
		mux.HandleFunc("/api/v1/", ar.API)
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, dashboardHTML)
	})
	h := http.Handler(mux)
	if ar != nil {
		h = ar.Handler(h)
	}
	if username != "" || password != "" {
		h = sessionAuth(h, username, password)
	}
	log.Info().Msg("Starting HTTP server on :8080")
	if e := http.ListenAndServe(":8080", h); e != nil {
		log.Error().Err(e).Msg("HTTP server stopped")
	}
}

func static(contentType, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		// Assets are embedded in the binary and have stable URLs. Revalidate them
		// so a container upgrade cannot leave a browser running stale player code.
		w.Header().Set("Cache-Control", "no-cache")
		fmt.Fprint(w, body)
	}
}

func liveResilientDashboardJS() string {
	old := `let h=new Hls({liveSyncDurationCount:2});h.loadSource(url);h.attachMedia(video);`
	new := `let h=new Hls({liveSyncDurationCount:1,liveMaxLatencyDurationCount:3,maxLiveSyncPlaybackRate:1.5,highBufferWatchdogPeriod:2,nudgeOffset:.2});h.on(Hls.Events.ERROR,(_,data)=>{if(!data.fatal)return;if(data.type===Hls.ErrorTypes.NETWORK_ERROR)h.startLoad(-1);else if(data.type===Hls.ErrorTypes.MEDIA_ERROR)h.recoverMediaError()});h.on(Hls.Events.LEVEL_UPDATED,()=>{if(which==="live"&&h.liveSyncPosition&&video.currentTime<h.liveSyncPosition-8)video.currentTime=h.liveSyncPosition});h.loadSource(url);h.attachMedia(video);`
	return strings.Replace(dashboardJS, old, new, 1)
}

func layoutFixedDashboardCSS() string {
	// Component display rules must never override the native hidden state.
	return `[hidden]{display:none!important}` + dashboardCSS
}

func login(username, password string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, loginHTML)
			return
		}
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Form.Get("username")), []byte(username)) != 1 || subtle.ConstantTimeCompare([]byte(r.Form.Get("password")), []byte(password)) != 1 {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, loginHTMLWithError)
			return
		}
		csrf, err := randomToken(24)
		if err != nil {
			http.Error(w, "unable to create session", http.StatusInternalServerError)
			return
		}
		claims := sessionClaims{Username: username, Expires: time.Now().Add(12 * time.Hour).Unix(), CSRF: csrf}
		http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: signClaims(claims, password), Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 12 * 60 * 60})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: "", Path: "/", HttpOnly: true, MaxAge: -1})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func sessionAuth(next http.Handler, username, password string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" || r.URL.Path == "/login" || strings.HasPrefix(r.URL.Path, "/assets/") {
			next.ServeHTTP(w, r)
			return
		}
		claims, ok := claimsFromRequest(r, password)
		if !ok || subtle.ConstantTimeCompare([]byte(claims.Username), []byte(username)) != 1 {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				http.Error(w, "authentication required", http.StatusUnauthorized)
			} else {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
			}
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(claims.CSRF)) != 1 {
			http.Error(w, "invalid CSRF token", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func claimsFromRequest(r *http.Request, key string) (sessionClaims, bool) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return sessionClaims{}, false
	}
	p := strings.Split(c.Value, ".")
	if len(p) != 2 {
		return sessionClaims{}, false
	}
	data, err := base64.RawURLEncoding.DecodeString(p[0])
	if err != nil {
		return sessionClaims{}, false
	}
	sig, err := base64.RawURLEncoding.DecodeString(p[1])
	if err != nil {
		return sessionClaims{}, false
	}
	h := hmac.New(sha256.New, []byte(key))
	h.Write(data)
	if !hmac.Equal(sig, h.Sum(nil)) {
		return sessionClaims{}, false
	}
	v := strings.Split(string(data), "|")
	if len(v) != 3 {
		return sessionClaims{}, false
	}
	expires, err := strconv.ParseInt(v[1], 10, 64)
	if err != nil || time.Now().Unix() >= expires {
		return sessionClaims{}, false
	}
	return sessionClaims{Username: v[0], Expires: expires, CSRF: v[2]}, true
}

func signClaims(c sessionClaims, key string) string {
	data := []byte(c.Username + "|" + strconv.FormatInt(c.Expires, 10) + "|" + c.CSRF)
	h := hmac.New(sha256.New, []byte(key))
	h.Write(data)
	return base64.RawURLEncoding.EncodeToString(data) + "." + base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}
func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

package provisioning

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/woliveiras/corsarr/internal/credentials"
)

func TestSeerrClientInitializesFromJellyfinAndCreatesArrConnections(t *testing.T) {
	initialized := false
	loginAttempts := 0
	created := make(map[string]map[string]any)
	enabled := make(map[string]bool)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		switch request.Method + " " + request.URL.Path {
		case "GET /api/v1/settings/public":
			_ = json.NewEncoder(response).Encode(map[string]bool{"initialized": initialized})
		case "GET /api/v1/status":
			_, _ = response.Write([]byte(`{"version":"3.5.2"}`))
		case "POST /api/v1/auth/jellyfin":
			loginAttempts++
			var body map[string]any
			_ = json.NewDecoder(request.Body).Decode(&body)
			if loginAttempts == 1 {
				if _, hasHostname := body["hostname"]; hasHostname {
					t.Errorf("expected existing Jellyfin login before configuration %#v", body)
				}
				response.WriteHeader(http.StatusInternalServerError)
				return
			}
			if body["username"] != "corsarr" || body["password"] != "private-password" ||
				body["hostname"] != "jellyfin" || body["serverType"] != float64(2) ||
				body["urlBase"] != "" {
				t.Errorf("unexpected Seerr login %#v", body)
			}
			http.SetCookie(response, &http.Cookie{Name: "connect.sid", Value: "local-session", Path: "/api"})
			_, _ = response.Write([]byte(`{"id":1}`))
		case "POST /api/v1/settings/jellyfin/library/sync":
			assertSeerrSession(t, request)
			_ = json.NewEncoder(response).Encode([]map[string]any{
				{"id": "movies", "name": "Movies (Corsarr)", "enabled": false},
				{"id": "shows", "name": "TV Shows (Corsarr)", "enabled": false},
				{"id": "music", "name": "Music", "enabled": true},
			})
		case "PUT /api/v1/settings/jellyfin/library/movies", "PUT /api/v1/settings/jellyfin/library/shows":
			assertSeerrSession(t, request)
			var body map[string]bool
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil || !body["enabled"] {
				t.Errorf("unexpected Jellyfin library update %v (%v)", body, err)
			}
			enabled[request.URL.Path] = true
			_, _ = response.Write([]byte(`{"enabled":true}`))
		case "GET /api/v1/settings/radarr", "GET /api/v1/settings/sonarr":
			assertSeerrSession(t, request)
			_, _ = response.Write([]byte("[]"))
		case "POST /api/v1/settings/radarr/test":
			writeSeerrTestResponse(response, "/data/library/movies")
		case "POST /api/v1/settings/sonarr/test":
			writeSeerrTestResponse(response, "/data/library/tv")
		case "POST /api/v1/settings/radarr":
			var body map[string]any
			_ = json.NewDecoder(request.Body).Decode(&body)
			created["radarr"] = body
			response.WriteHeader(http.StatusCreated)
		case "POST /api/v1/settings/sonarr":
			var body map[string]any
			_ = json.NewDecoder(request.Body).Decode(&body)
			created["sonarr"] = body
			response.WriteHeader(http.StatusCreated)
		case "POST /api/v1/settings/initialize":
			initialized = true
			_, _ = response.Write([]byte(`{"initialized":true}`))
		default:
			t.Errorf("unexpected request %s %s", request.Method, request.URL.Path)
		}
	}))
	defer server.Close()

	client := NewSeerrClient(readinessResolver{url: server.URL})
	err := client.EnsureSetup(
		context.Background(),
		credentials.NewSecret("private-password"),
		APIKey{value: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
		APIKey{value: "cccccccccccccccccccccccccccccccc"},
	)
	if err != nil {
		t.Fatalf("configure Seerr: %v", err)
	}
	if !initialized {
		t.Fatal("expected Seerr initialization")
	}
	if loginAttempts != 2 {
		t.Fatalf("expected existing login followed by first-run configuration, got %d attempts", loginAttempts)
	}
	if len(enabled) != 2 {
		t.Fatalf("expected both disabled libraries to be enabled, got %v", enabled)
	}
	for _, app := range []string{"radarr", "sonarr"} {
		settings := created[app]
		if settings["name"] != map[string]string{"radarr": "Radarr (Corsarr)", "sonarr": "Sonarr (Corsarr)"}[app] ||
			settings["activeProfileName"] != "Any" || settings["isDefault"] != true || settings["syncEnabled"] != true {
			t.Fatalf("unexpected %s settings %#v", app, settings)
		}
	}
}

func TestSeerrClientReconcilesPreviousImage(t *testing.T) {
	librariesEnabled := false
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		query := request.URL.Query()
		switch {
		case request.Method == http.MethodGet && request.URL.Path == "/api/v1/status":
			_, _ = response.Write([]byte(`{"version":"3.4.1"}`))
		case request.Method == http.MethodGet && request.URL.Path == "/api/v1/settings/jellyfin/library" && query.Get("sync") == "true":
			_, _ = response.Write([]byte(`[{"id":"shows"},{"id":"movies","enabled":true}]`))
		case request.Method == http.MethodGet && request.URL.Path == "/api/v1/settings/jellyfin/library" && query.Get("enable") == "movies,shows":
			librariesEnabled = true
			_, _ = response.Write([]byte(`[]`))
		default:
			t.Errorf("unexpected request %s %s", request.Method, request.URL)
			http.NotFound(response, request)
		}
	}))
	defer server.Close()

	client := NewSeerrClient(readinessResolver{url: server.URL})
	if err := client.enableJellyfinLibraries(context.Background()); err != nil || !librariesEnabled {
		t.Fatalf("expected the previous image to enable libraries, got %v", err)
	}
}

func TestSelectSeerrProfilePrefersCorsarrManagedProfile(t *testing.T) {
	profiles := []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}{
		{ID: 1, Name: "Any"},
		{ID: 9, Name: "Corsarr - Equilibrado 1080p"},
		{ID: 3, Name: "HD"},
	}

	id, name, ok := selectSeerrProfile(profiles)
	if !ok || id != 9 || name != "Corsarr - Equilibrado 1080p" {
		t.Fatalf("expected Corsarr profile, got id=%d name=%q ok=%t", id, name, ok)
	}
}

func assertSeerrSession(t *testing.T, request *http.Request) {
	t.Helper()
	cookie, err := request.Cookie("connect.sid")
	if err != nil || cookie.Value != "local-session" {
		t.Fatalf("expected Seerr session cookie, got %#v (%v)", cookie, err)
	}
}

func writeSeerrTestResponse(response http.ResponseWriter, root string) {
	_ = json.NewEncoder(response).Encode(map[string]any{
		"profiles":    []map[string]any{{"id": 5, "name": "HD"}, {"id": 1, "name": "Any"}},
		"rootFolders": []map[string]any{{"id": 1, "path": root}},
		"tags":        []any{},
		"urlBase":     "",
	})
}

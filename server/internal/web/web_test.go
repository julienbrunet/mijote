package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFamilyPlannerRoutes(t *testing.T) {
	mux := http.NewServeMux()
	Routes(mux, func(context.Context) (bool, error) { return false, nil })
	for _, test := range []struct {
		path    string
		status  int
		content string
	}{
		{"/app", http.StatusPermanentRedirect, "/app/"},
		{"/app/", http.StatusOK, "Planning familial"},
		{"/app/planner.js", http.StatusOK, "/menu/confirm"},
		{"/app/planner.css", http.StatusOK, ".slots"},
		{"/app/shell.js", http.StatusOK, "nav-toggle"},
		{"/app/inter-regular.woff2", http.StatusOK, "wOF2"},
		{"/app/private", http.StatusNotFound, ""},
	} {
		t.Run(test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
			if response.Code != test.status || !strings.Contains(response.Body.String(), test.content) {
				t.Fatalf("unexpected response for %s: %d", test.path, response.Code)
			}
		})
	}
}

func TestLoginPasswordVisibility(t *testing.T) {
	html := string(plannerHTML())
	for _, content := range []string{
		`type="password" name="password"`,
		`class="password-toggle" type="button"`,
		`aria-label="Afficher le mot de passe" aria-pressed="false"`,
	} {
		if !strings.Contains(html, content) {
			t.Errorf("login page does not contain %q", content)
		}
	}
	script, err := assets.ReadFile("planner.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(script), `password.type = show ? "text" : "password"`) {
		t.Error("login script does not toggle password visibility")
	}
}

func TestCopyMealCalendar(t *testing.T) {
	script, err := assets.ReadFile("planner.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, content := range []string{
		`class: "copy-calendar"`,
		`"+ Copier ici"`,
		`"Remplacer ce repas"`,
		`range(minimum, maximum)`,
	} {
		if !strings.Contains(string(script), content) {
			t.Errorf("copy calendar script does not contain %q", content)
		}
	}
	style, err := assets.ReadFile("planner.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, content := range []string{".copy-slot.free", ".copy-confirm-backdrop"} {
		if !strings.Contains(string(style), content) {
			t.Errorf("copy calendar style does not contain %q", content)
		}
	}
}

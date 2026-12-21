package html_test

import (
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bit8bytes/x/html"
	"github.com/bit8bytes/x/httperr"
)

func newRenderer(cache map[string]*template.Template) *html.HTML {
	return html.New(html.Options{
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		Cache:         cache,
		ErrorTemplate: "error.tmpl",
	})
}

// A missing template must not write anything before returning the error.
func TestRenderTemplateNotFound(t *testing.T) {
	rnd := newRenderer(map[string]*template.Template{})
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	err := rnd.Render(w, r, http.StatusOK, "missing.tmpl", nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if w.Body.Len() != 0 {
		t.Fatal("partial response written before error was returned")
	}
}

// Render must set Content-Type and the given status code on a successful write.
func TestRenderSuccess(t *testing.T) {
	tmpl := template.Must(template.New("root").Parse("<html></html>"))
	rnd := newRenderer(map[string]*template.Template{"page.tmpl": tmpl})
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	if err := rnd.Render(w, r, http.StatusCreated, "page.tmpl", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d", w.Code, http.StatusCreated)
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Fatalf("got Content-Type %q", ct)
	}
}

// Handle must fall back to http.Error when the error template is also missing.
func TestHandleFallback(t *testing.T) {
	rnd := newRenderer(map[string]*template.Template{})
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	rnd.Handle(func(w http.ResponseWriter, r *http.Request) *httperr.Error {
		return httperr.NotFound(nil)
	}).ServeHTTP(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want %d", w.Code, http.StatusNotFound)
	}
}

package httperr_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/bit8bytes/x/httperr"
)

var errSentinel = errors.New("oops")

// Leaking an override message as the default would silently break all callers that rely on it.
func TestDefaults(t *testing.T) {
	cases := []struct {
		got  *httperr.Error
		msg  string
		code int
	}{
		{httperr.BadRequest(errSentinel), "Bad request.", http.StatusBadRequest},
		{httperr.InternalServerError(errSentinel), "Something went wrong.", http.StatusInternalServerError},
		{httperr.NotFound(errSentinel), "Not found.", http.StatusNotFound},
	}
	for _, c := range cases {
		if c.got.Message != c.msg {
			t.Errorf("message: got %q, want %q", c.got.Message, c.msg)
		}
		if c.got.Code != c.code {
			t.Errorf("code: got %d, want %d", c.got.Code, c.code)
		}
	}
}

// A caller-supplied message must reach the renderer unchanged for i18n to work.
func TestMessageOverride(t *testing.T) {
	cases := []*httperr.Error{
		httperr.BadRequest(errSentinel, "Mauvaise requête."),
		httperr.InternalServerError(errSentinel, "Une erreur est survenue."),
		httperr.NotFound(errSentinel, "Introuvable."),
	}
	want := []string{"Mauvaise requête.", "Une erreur est survenue.", "Introuvable."}
	for i, e := range cases {
		if e.Message != want[i] {
			t.Errorf("got %q, want %q", e.Message, want[i])
		}
	}
}

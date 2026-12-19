package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func get(h http.Handler) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	return rec
}

func post(h http.Handler, name, message string) *httptest.ResponseRecorder {
	form := url.Values{"name": {name}, "message": {message}}
	req := httptest.NewRequest("POST", "/entries", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func mustPost(t *testing.T, h http.Handler, name, message string) {
	t.Helper()
	if rec := post(h, name, message); rec.Code != http.StatusSeeOther {
		t.Fatalf("POST %q, %q = %d, want 303", name, message, rec.Code)
	}
}

func TestGetEmptyPage(t *testing.T) {
	s, _ := openTemp(t)
	rec := get(handler(s))
	if rec.Code != http.StatusOK {
		t.Errorf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{`<form method="post" action="/entries">`, `name="name"`, `name="message"`, "No entries yet."} {
		if !strings.Contains(body, want) {
			t.Errorf("GET / does not contain %q", want)
		}
	}
}

func TestPost(t *testing.T) {
	s, _ := openTemp(t)
	h := handler(s)
	rec := post(h, "Ada", "Hello!")
	if rec.Code != http.StatusSeeOther {
		t.Errorf("POST = %d, want 303", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/" {
		t.Errorf("POST Location = %q, want %q", loc, "/")
	}

	body := get(h).Body.String()
	for _, want := range []string{"Ada", "Hello!"} {
		if !strings.Contains(body, want) {
			t.Errorf("GET / after POST does not contain %q", want)
		}
	}
}

func TestPostNewestFirst(t *testing.T) {
	s, _ := openTemp(t)
	h := handler(s)
	mustPost(t, h, "Ada", "first")
	mustPost(t, h, "Grace", "second")

	body := get(h).Body.String()
	first, second := strings.Index(body, "Ada"), strings.Index(body, "Grace")
	if first < 0 || second < 0 || second > first {
		t.Errorf("GET / shows Ada at %d and Grace at %d, want Grace first", first, second)
	}
}

func TestPostInvalid(t *testing.T) {
	tests := []struct {
		desc, name, message string
	}{
		{"empty name", "", "A message"},
		{"empty message", "Ada", ""},
		{"name of 51 characters", strings.Repeat("n", 51), "A message"},
		{"message of 501 characters", "Ada", strings.Repeat("m", 501)},
	}
	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			s, _ := openTemp(t)
			rec := post(handler(s), tt.name, tt.message)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("POST = %d, want 400", rec.Code)
			}
			if n := len(s.List()); n != 0 {
				t.Errorf("POST added %d entries, want none", n)
			}
			body := rec.Body.String()
			for _, want := range []string{`value="` + tt.name + `"`, ">" + tt.message + "</textarea>"} {
				if !strings.Contains(body, want) {
					t.Errorf("POST response does not contain %q", want)
				}
			}
		})
	}
}

func TestPostTooLarge(t *testing.T) {
	s, _ := openTemp(t)
	rec := post(handler(s), "Ada", strings.Repeat("m", maxBodyBytes))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("POST = %d, want 400", rec.Code)
	}
	if n := len(s.List()); n != 0 {
		t.Errorf("POST added %d entries, want none", n)
	}
}

func TestPostCountsRunes(t *testing.T) {
	s, _ := openTemp(t)
	mustPost(t, handler(s), strings.Repeat("é", 50), "Hello!")
}

func TestPostEscapesMessage(t *testing.T) {
	s, _ := openTemp(t)
	h := handler(s)
	mustPost(t, h, "Ada", "<script>alert(1)</script>")

	body := get(h).Body.String()
	if strings.Contains(body, "<script>") {
		t.Error("GET / contains an unescaped <script>")
	}
	if want := "&lt;script&gt;alert(1)&lt;/script&gt;"; !strings.Contains(body, want) {
		t.Errorf("GET / does not contain %q", want)
	}
}

func TestPostNormalizesLineBreaks(t *testing.T) {
	s, _ := openTemp(t)
	mustPost(t, handler(s), "Ada", "one\r\ntwo")
	if got, want := s.List()[0].Message, "one\ntwo"; got != want {
		t.Errorf("stored message = %q, want %q", got, want)
	}
}

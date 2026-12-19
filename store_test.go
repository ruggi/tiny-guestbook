package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// openTemp opens a store on a new file in a temporary directory and closes
// it when the test ends.
func openTemp(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "guestbook.jsonl")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, path
}

func mustAdd(t *testing.T, s *Store, name, message string) {
	t.Helper()
	if _, err := s.Add(name, message); err != nil {
		t.Fatal(err)
	}
}

func names(entries []Entry) []string {
	var out []string
	for _, e := range entries {
		out = append(out, e.Name)
	}
	return out
}

func TestAddList(t *testing.T) {
	s, _ := openTemp(t)
	mustAdd(t, s, "Ada", "Hello!")

	list := s.List()
	if len(list) != 1 {
		t.Fatalf("List() has %d entries, want 1", len(list))
	}
	e := list[0]
	if e.Name != "Ada" || e.Message != "Hello!" {
		t.Errorf("List()[0] = %q, %q, want %q, %q", e.Name, e.Message, "Ada", "Hello!")
	}
	if e.Time.IsZero() || e.Time.Location() != time.UTC {
		t.Errorf("List()[0].Time = %v, want a non-zero UTC time", e.Time)
	}
}

func TestListNewestFirst(t *testing.T) {
	s, _ := openTemp(t)
	for _, name := range []string{"first", "second", "third"} {
		mustAdd(t, s, name, "hi")
	}

	got := names(s.List())
	want := []string{"third", "second", "first"}
	if !slices.Equal(got, want) {
		t.Errorf("List() names = %q, want %q", got, want)
	}
}

func TestReopen(t *testing.T) {
	s, path := openTemp(t)
	mustAdd(t, s, "Ada", "Hello!")
	mustAdd(t, s, "Grace", "Two\nlines")
	want := s.List()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	got := s.List()
	same := func(a, b Entry) bool {
		return a.Name == b.Name && a.Message == b.Message && a.Time.Equal(b.Time)
	}
	if !slices.EqualFunc(got, want, same) {
		t.Errorf("after reopening, List() = %v, want %v", got, want)
	}
}

func TestOpenCreatesFile(t *testing.T) {
	s, path := openTemp(t)
	if _, err := os.Stat(path); err != nil {
		t.Errorf("Open did not create the file: %v", err)
	}
	if list := s.List(); len(list) != 0 {
		t.Errorf("List() = %v, want no entries", list)
	}
}

func TestOpenMalformedLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "guestbook.jsonl")
	data := `{"name":"Ada","message":"Hello!","time":"2026-12-19T10:00:00Z"}

{"name":"Grace",
`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}

	s, err := Open(path)
	if err == nil {
		s.Close()
		t.Fatal("Open succeeded, want an error")
	}
	if want := path + ":3:"; !strings.HasPrefix(err.Error(), want) {
		t.Errorf("Open error = %q, want it to start with %q", err, want)
	}
}

func TestListReturnsCopy(t *testing.T) {
	s, _ := openTemp(t)
	mustAdd(t, s, "Ada", "Hello!")

	list := s.List()
	list[0].Name = "changed"
	if got := s.List()[0].Name; got != "Ada" {
		t.Errorf("after changing the returned slice, List()[0].Name = %q, want %q", got, "Ada")
	}
}

func TestAddAfterLineWithoutBreak(t *testing.T) {
	path := filepath.Join(t.TempDir(), "guestbook.jsonl")
	data := `{"name":"Ada","message":"Hello!","time":"2026-12-19T10:00:00Z"}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	mustAdd(t, s, "Grace", "Hi!")
	s.Close()

	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got, want := names(s.List()), []string{"Grace", "Ada"}; !slices.Equal(got, want) {
		t.Errorf("List() names = %q, want %q", got, want)
	}
}

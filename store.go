package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"sync"
	"time"
)

// Entry is one message left in the guestbook.
type Entry struct {
	Name    string    `json:"name"`
	Message string    `json:"message"`
	Time    time.Time `json:"time"` // when the entry was added, in UTC
}

// Store keeps the guestbook entries in a JSON Lines file, one entry per
// line, oldest first. It also holds every entry in memory, so reading the
// list never touches the disk. A Store is safe for concurrent use.
type Store struct {
	mu      sync.Mutex
	file    *os.File
	entries []Entry // oldest first, as in the file
}

// Open loads the entries from the file at path, creating the file if it does
// not exist, and keeps it open for appending. Blank lines are skipped. A line
// that is not a valid entry makes Open fail with an error that starts with the
// path and the line number, such as "guestbook.jsonl:3: ...". If the file
// does not end with a line break, Open adds one, so that the next entry starts
// on a line of its own.
func Open(path string) (_ *Store, err error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			f.Close()
		}
	}()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for i, line := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var e Entry
		if err := json.Unmarshal(line, &e); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, i+1, err)
		}
		entries = append(entries, e)
	}
	if len(data) > 0 && data[len(data)-1] != '\n' {
		if _, err := f.Write([]byte("\n")); err != nil {
			return nil, err
		}
	}
	return &Store{file: f, entries: entries}, nil
}

// Add stamps a new entry with the current time in UTC and appends it to the
// file. The entry is in the list only once it has been written and synced to
// disk. If that fails, Add returns the error and the list does not change.
// Add stores name and message as they are: checking them is up to the caller.
func (s *Store) Add(name, message string) (Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := Entry{Name: name, Message: message, Time: time.Now().UTC()}
	line, err := json.Marshal(e)
	if err != nil {
		return Entry{}, err
	}
	if _, err := s.file.Write(append(line, '\n')); err != nil {
		return Entry{}, err
	}
	if err := s.file.Sync(); err != nil {
		return Entry{}, err
	}
	s.entries = append(s.entries, e)
	return e, nil
}

// List returns the entries newest first. The slice is a copy, so the caller
// may change it.
func (s *Store) List() []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := slices.Clone(s.entries)
	slices.Reverse(list)
	return list
}

// Close closes the file. The Store must not be used afterwards.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.file.Close()
}

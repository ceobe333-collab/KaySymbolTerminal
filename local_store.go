package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Controller-thread only. Keep failed stores visible until the same file saves.
var unsaved = map[string]bool{}

func saveDocument(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err == nil {
		err = writeDocument(path, data)
	}
	if err != nil {
		unsaved[path] = true
	} else {
		delete(unsaved, path)
	}
	return err
}
func storeIssues() string {
	var names []string
	for key := range unsaved {
		names = append(names, filepath.Base(key))
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}
func writeDocument(path string, data []byte) error {
	if path == "" || !json.Valid(data) {
		return errors.New("missing path or invalid JSON")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if old, err := os.ReadFile(path); err == nil {
		if !json.Valid(old) {
			return errors.New("cannot overwrite an unreadable document")
		}
		if err := replaceBytes(path+".bak", old); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return replaceBytes(path, data)
}
func replaceBytes(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".kay-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	n, err := f.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = f.Sync()
	}
	ce := f.Close()
	if err != nil {
		return err
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), path)
}

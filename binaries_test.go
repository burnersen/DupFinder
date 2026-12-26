// DupFinder (https://github.com/burnersen/DupFinder)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// Only a build DupFinder downloaded itself is replaced, never the user's own
// copy, and a failed update leaves the old one in place.
func TestUpdateReplacesOnlyOwnDownloads(t *testing.T) {
	sum := func(s string) string {
		h := sha256.Sum256([]byte(s))
		return hex.EncodeToString(h[:])
	}
	e := runtimeEntry{Name: "new", Replaces: []oldProgram{
		{File: "ffmpeg.exe", From: "old", Size: 3, SHA256: sum("old")},
		{File: "ffprobe.exe", From: "old", Size: 3, SHA256: sum("prb")},
	}}
	for name, c := range map[string]struct {
		ffmpeg, ffprobe string
		want            bool
	}{
		"both old":             {"old", "prb", true},
		"only ffprobe left":    {"new!", "prb", true},
		"already current":      {"new!", "new!", false},
		"own copy, same size":  {"own", "own", false},
		"own copy, other size": {"my own", "my own", false},
	} {
		dir := t.TempDir()
		for file, content := range map[string]string{"ffmpeg.exe": c.ffmpeg, "ffprobe.exe": c.ffprobe} {
			if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		called := false
		updateFFmpeg(newOutput(io.Discard, io.Discard), dir, e, func() error {
			called = true
			return errors.New("no internet")
		})
		if called != c.want {
			t.Errorf("%s: download called = %v, want %v", name, called, c.want)
		}
		if b, _ := os.ReadFile(filepath.Join(dir, "ffmpeg.exe")); string(b) != c.ffmpeg {
			t.Errorf("%s: ffmpeg.exe changed to %q after a failed update", name, b)
		}
	}
}

func TestRuntimeJSONReplacesEarlierBuilds(t *testing.T) {
	rt, err := loadRuntime()
	if err != nil {
		t.Fatal(err)
	}
	if len(rt.FFmpeg.Replaces) == 0 {
		t.Fatal("runtime.json: replaces is empty, existing users would keep the old FFmpeg")
	}
}

// DupFinder (https://github.com/burnersen/DupFinder)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Where ffmpeg.exe and ffprobe.exe come from, and the scratch folder for the
// frames DupFinder hashes.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

type binaryPaths struct {
	ffprobe string // ffprobe.exe in the bin folder next to DupFinder.exe
	ffmpeg  string // ffmpeg.exe, same place
	tempDir string // scratch folder for hash frames, removed by cleanup
}

// ensureBinaries makes sure ffmpeg.exe and ffprobe.exe are in binDir (the
// folder "bin" next to the exe) and nowhere else. If one is missing, the
// pinned FFmpeg build is downloaded (download.go): it is not shipped with
// DupFinder. A build an earlier DupFinder downloaded is replaced by the pinned
// one (security fixes); a copy the user put there is used as it is.
func ensureBinaries(out *output, binDir string) (*binaryPaths, error) {
	ffmpegPath := filepath.Join(binDir, "ffmpeg.exe")
	ffprobePath := filepath.Join(binDir, "ffprobe.exe")

	if fileExists(ffmpegPath) && fileExists(ffprobePath) {
		rt, err := loadRuntime()
		if err != nil {
			return nil, err
		}
		updateFFmpeg(out, binDir, rt.FFmpeg, func() error { return downloadFFmpeg(appCtx, out, binDir) })
		out.OK("FFmpeg found.")
	} else {
		out.Step("FFmpeg is missing, downloading it once (about 250 MB)...")
		if err := downloadFFmpeg(appCtx, out, binDir); err != nil {
			var ue *UserError
			if errors.As(err, &ue) {
				ue.Hint += " Or put ffmpeg.exe and ffprobe.exe (Windows build from https://github.com/BtbN/FFmpeg-Builds) into " + binDir
				return nil, ue
			}
			return nil, userError(err, "Cannot set up FFmpeg",
				"Put ffmpeg.exe and ffprobe.exe (Windows build from https://github.com/BtbN/FFmpeg-Builds) into "+binDir)
		}
		if !fileExists(ffmpegPath) || !fileExists(ffprobePath) {
			return nil, fmt.Errorf("ffmpeg.exe or ffprobe.exe still missing after the download")
		}
	}

	tempDir, err := os.MkdirTemp("", "dupfinder-scratch-*")
	if err != nil {
		return nil, fmt.Errorf("create a scratch folder: %w", err)
	}
	return &binaryPaths{ffprobe: ffprobePath, ffmpeg: ffmpegPath, tempDir: tempDir}, nil
}

// updateFFmpeg replaces an FFmpeg that an earlier DupFinder downloaded. If
// that fails (e.g. no internet), the old one stays and DupFinder goes on:
// the next start tries again.
func updateFFmpeg(out *output, binDir string, e runtimeEntry, download func() error) {
	from := downloadedEarlier(binDir, e.Replaces)
	if from == "" {
		return
	}
	slog.Info("replacing FFmpeg", "old", from, "new", e.Name)
	out.Step(fmt.Sprintf("Updating FFmpeg to %s once (security fixes, about 250 MB)...", e.Name))
	if err := download(); err != nil {
		slog.Warn("FFmpeg not updated", "err", err)
		out.Warn("FFmpeg could not be updated, DupFinder uses the old one for now and tries again on the next start.")
	}
}

// downloadedEarlier names the earlier build ffmpeg.exe or ffprobe.exe in
// binDir comes from, or "" if both are something else. The size is compared
// first, so a current or own copy is not read on every start.
func downloadedEarlier(binDir string, old []oldProgram) string {
	for _, o := range old {
		p := filepath.Join(binDir, o.File)
		if info, err := os.Stat(p); err != nil || info.Size() != o.Size {
			continue
		}
		sum, err := programSHA256(p)
		if err != nil {
			slog.Warn("cannot check FFmpeg", "path", p, "err", err)
			continue
		}
		if sum == o.SHA256 {
			return o.From
		}
	}
	return ""
}

func programSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// fileExists reports whether p is an existing, non-empty file (no folder).
func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir() && info.Size() > 0
}

func (bp *binaryPaths) cleanup() {
	if bp != nil && bp.tempDir != "" {
		os.RemoveAll(bp.tempDir) // ignore: only scratch frames, the system cleans its temp folder too
	}
}

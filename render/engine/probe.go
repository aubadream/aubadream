// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Aubadream

// Package engine is Aubadream's video engine: static FFmpeg through
// ffmpeg-statigo (cgo). It lives in its own module so the main module stays
// pure Go; it is the only package that imports ffmpeg-statigo, unsafe or C
// (rule go-imports).
package engine

import (
	"fmt"
	"unsafe"

	ffmpeg "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
)

// Probe is what the engine reads of a media file.
type Probe struct {
	Path    string `json:"path"`
	Streams uint   `json:"streams"`
	Video   *Video `json:"video,omitempty"`
}

// Video describes the file's best video stream.
type Video struct {
	Codec  string `json:"codec"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// ProbeFile opens a media file and reads its streams.
func ProbeFile(path string) (Probe, error) {
	in, err := av.Open(path)
	if err != nil {
		return Probe{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer in.Close()
	p := Probe{Path: path, Streams: in.NbStreams()}
	stream, err := in.BestStream(ffmpeg.AVMediaTypeVideo)
	if err != nil {
		return p, nil // no video stream: an audio file, a MIDI render...
	}
	par := stream.Codecpar()
	p.Video = &Video{
		Codec:  ffmpeg.AVCodecGetName(par.CodecId()).String(),
		Width:  par.Width(),
		Height: par.Height(),
	}
	return p, nil
}

// Encoders lists the video encoders this static FFmpeg was built with
// (h264_vulkan, libx265, ffv1...): what a build really holds, read from
// the library rather than from its documentation.
func Encoders() []string {
	var names []string
	var opaque unsafe.Pointer
	for c := ffmpeg.AVCodecIterate(&opaque); c != nil; c = ffmpeg.AVCodecIterate(&opaque) {
		if is, _ := ffmpeg.AVCodecIsEncoder(c); is != 0 && c.Type() == ffmpeg.AVMediaTypeVideo {
			names = append(names, c.Name().String())
		}
	}
	return names
}

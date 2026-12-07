// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Aubadream

// Command aubadream-render is Aubadream's render worker. It encodes the
// frames a film's Python draws on the GPU: raw RGBA on stdin into a video
// file with any encoder of its static FFmpeg (ffmpeg-statigo, `default`
// profile), joins the files of shots encoded in parallel, and probes media
// files. Which encoder serves which use is the caller's choice. It is a
// program of its own, free software under the GPL: its callers run it as a
// separate process.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/emerickchasse/aubadream/render/engine"
)

// version is stamped by the release build (-ldflags "-X main.version=...").
var version = "dev"

const license = `aubadream-render, Copyright (C) 2026 Aubadream.
Free software under the GNU General Public License, version 3, with no
warranty. It links FFmpeg with x264 and x265.
Source: https://github.com/Aubadream/Aubadream/tree/main/render`

const usage = `usage: aubadream-render version | license | encoders | probe <file>
       aubadream-render encode --encoder E --pix P [--opt key=value]... [--audio sound] --width W --height H --fps N --out file
       aubadream-render concat --out file [--audio sound] <file>...`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "aubadream-render:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("%s", usage)
	}
	switch args[0] {
	case "version":
		fmt.Println(version)
		return nil
	case "license":
		fmt.Println(license)
		return nil
	case "encoders":
		return printJSON(engine.Encoders())
	case "probe":
		if len(args) != 2 {
			return fmt.Errorf("%s", usage)
		}
		p, err := engine.ProbeFile(args[1])
		if err != nil {
			return err
		}
		return printJSON(p)
	case "encode":
		return encode(args[1:])
	case "concat":
		fs := flag.NewFlagSet("concat", flag.ContinueOnError)
		out := fs.String("out", "film.mp4", "the file to write")
		audio := fs.String("audio", "", "a sound file to lay under the joined video")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return engine.Concat(*out, fs.Args(), *audio)
	}
	return fmt.Errorf("%s", usage)
}

func printJSON[T []string | engine.Probe](v T) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

// encode reads raw RGBA frames on stdin until it closes, and writes the file.
func encode(args []string) error {
	fs := flag.NewFlagSet("encode", flag.ContinueOnError)
	o := engine.EncodeOptions{Opts: map[string]string{}}
	fs.IntVar(&o.Width, "width", 1920, "frame width in pixels")
	fs.IntVar(&o.Height, "height", 1080, "frame height in pixels")
	fs.IntVar(&o.FPS, "fps", 24, "frames per second")
	fs.StringVar(&o.Encoder, "encoder", "hevc_vulkan", "an encoder of this build (aubadream-render encoders)")
	fs.StringVar(&o.Pix, "pix", "nv12", "the pixel format the encoder is fed: yuv420p, yuv444p, nv12, bgr0, rgb0")
	fs.StringVar(&o.Out, "out", "film.mp4", "the file to write (.mp4, .mkv)")
	fs.StringVar(&o.Audio, "audio", "", "a sound file to lay under the video (AAC in MP4, FLAC in MKV)")
	fs.Func("opt", "an encoder option, key=value (repeat it)", func(s string) error {
		key, value, ok := strings.Cut(s, "=")
		if !ok || key == "" {
			return fmt.Errorf("--opt %q: write key=value", s)
		}
		o.Opts[key] = value
		return nil
	})
	if err := fs.Parse(args); err != nil {
		return err
	}
	n, err := engine.Encode(bufio.NewReaderSize(os.Stdin, 1<<22), o)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "%d frames, %s, %s\n", n, o.Encoder, o.Out)
	return nil
}

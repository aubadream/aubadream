// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Aubadream

package engine

import (
	"errors"
	"fmt"
	"io"

	ffmpeg "github.com/linuxmatters/ffmpeg-statigo"
)

func (e *Encoder) openStream(out *ffmpeg.CStr, pix ffmpeg.AVPixelFormat) error {
	e.stream = ffmpeg.AVFormatNewStream(e.format, nil)
	par := e.stream.Codecpar()
	if _, err := ffmpeg.AVCodecParametersFromContext(par, e.codec); err != nil {
		return err
	}
	if par.CodecId() == ffmpeg.AVCodecIdHevc && e.format.Oformat().Name().String() == "mp4" {
		par.SetCodecTag(uint32('h') | uint32('v')<<8 | uint32('c')<<16 | uint32('1')<<24) // hvc1: what Apple players read
	}
	e.stream.SetTimeBase(e.codec.TimeBase())
	if e.format.Oformat().Flags()&ffmpeg.AVFmtNofile == 0 {
		var pb *ffmpeg.AVIOContext
		if _, err := ffmpeg.AVIOOpen(&pb, out, ffmpeg.AVIOFlagWrite); err != nil {
			return fmt.Errorf("write %s: %w", e.opts.Out, err)
		}
		e.format.SetPb(pb)
	}
	if e.opts.Audio != "" {
		sound, err := newSoundtrack(e.format, e.opts.Audio)
		if err != nil {
			return err
		}
		e.sound = sound
	}
	if _, err := ffmpeg.AVFormatWriteHeader(e.format, nil); err != nil {
		return err
	}
	e.frame = ffmpeg.AVFrameAlloc()
	e.frame.SetFormat(int(pix))
	e.frame.SetWidth(e.opts.Width)
	e.frame.SetHeight(e.opts.Height)
	if _, err := ffmpeg.AVFrameGetBuffer(e.frame, 0); err != nil {
		return err
	}
	e.packet = ffmpeg.AVPacketAlloc()
	return nil
}

// closeOutput closes an output's file and frees it.
func closeOutput(format *ffmpeg.AVFormatContext) {
	if format == nil {
		return
	}
	if pb := format.Pb(); pb != nil && format.Oformat().Flags()&ffmpeg.AVFmtNofile == 0 {
		_, _ = ffmpeg.AVIOClosep(&pb)
	}
	ffmpeg.AVFormatFreeContext(format)
}

// Encode reads RGBA frames from r until it ends and encodes them all;
// returns how many.
func Encode(r io.Reader, o EncodeOptions) (int, error) {
	e, err := NewEncoder(o)
	if err != nil {
		return 0, err
	}
	buf := make([]byte, o.Width*o.Height*4)
	for n := 0; ; n++ {
		if _, err := io.ReadFull(r, buf); err != nil {
			if errors.Is(err, io.EOF) {
				return n, e.Close()
			}
			e.free()
			return n, fmt.Errorf("frame %d: %w", n, err)
		}
		if err := e.Write(buf); err != nil {
			e.free()
			return n, fmt.Errorf("frame %d: %w", n, err)
		}
	}
}

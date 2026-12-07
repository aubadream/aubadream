// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Aubadream

package engine

import (
	"errors"
	"fmt"

	ffmpeg "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
)

// Concat joins the video streams of files encoded with the same encoder
// and settings (one per shot, made in parallel) into out, without
// re-encoding: packets are copied, their timestamps shifted past the files
// before them. The first file gives the stream's parameters. audio, when
// not empty, is laid under the joined video (soundtrack).
func Concat(out string, inputs []string, audio string) error {
	if len(inputs) == 0 {
		return fmt.Errorf("concat needs at least one file")
	}
	first, err := av.Open(inputs[0])
	if err != nil {
		return fmt.Errorf("open %s: %w", inputs[0], err)
	}
	stream, err := first.BestStream(ffmpeg.AVMediaTypeVideo)
	if err != nil {
		_ = first.Close()
		return fmt.Errorf("%s: no video stream: %w", inputs[0], err)
	}
	var format *ffmpeg.AVFormatContext
	name := ffmpeg.ToCStr(out)
	defer name.Free()
	if _, err := ffmpeg.AVFormatAllocOutputContext2(&format, nil, nil, name); err != nil {
		_ = first.Close()
		return fmt.Errorf("output %s: %w", out, err)
	}
	defer closeOutput(format)
	dst := ffmpeg.AVFormatNewStream(format, nil)
	_, err = ffmpeg.AVCodecParametersCopy(dst.Codecpar(), stream.Codecpar())
	tb := stream.TimeBase()
	_ = first.Close()
	if err != nil {
		return err
	}
	par := dst.Codecpar()
	par.SetCodecTag(0)
	if par.CodecId() == ffmpeg.AVCodecIdHevc && format.Oformat().Name().String() == "mp4" {
		par.SetCodecTag(uint32('h') | uint32('v')<<8 | uint32('c')<<16 | uint32('1')<<24)
	}
	dst.SetTimeBase(tb)
	var sound *soundtrack
	if audio != "" {
		if sound, err = newSoundtrack(format, audio); err != nil {
			return err
		}
		defer sound.close()
	}
	if format.Oformat().Flags()&ffmpeg.AVFmtNofile == 0 {
		var pb *ffmpeg.AVIOContext
		if _, err := ffmpeg.AVIOOpen(&pb, name, ffmpeg.AVIOFlagWrite); err != nil {
			return fmt.Errorf("write %s: %w", out, err)
		}
		format.SetPb(pb)
	}
	if _, err := ffmpeg.AVFormatWriteHeader(format, nil); err != nil {
		return err
	}
	offset := int64(0)
	for _, path := range inputs {
		end, err := appendFile(format, dst, path, offset, sound)
		if err != nil {
			return err
		}
		offset = end
	}
	if sound != nil {
		if err := sound.finish(float64(offset) * float64(tb.Num()) / float64(tb.Den())); err != nil {
			return err
		}
	}
	_, err = ffmpeg.AVWriteTrailer(format)
	return err
}

// appendFile copies path's video packets into format's stream dst, shifted
// by offset (in dst's time base); returns where the file ends.
func appendFile(format *ffmpeg.AVFormatContext, dst *ffmpeg.AVStream, path string, offset int64, sound *soundtrack) (int64, error) {
	in, err := av.Open(path)
	if err != nil {
		return 0, fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = in.Close() }()
	src, err := in.BestStream(ffmpeg.AVMediaTypeVideo)
	if err != nil {
		return 0, fmt.Errorf("%s: no video stream: %w", path, err)
	}
	pkt := ffmpeg.AVPacketAlloc()
	defer ffmpeg.AVPacketFree(&pkt)
	end := offset
	for {
		if err := in.ReadPacket(pkt); err != nil {
			if errors.Is(err, ffmpeg.AVErrorEOF) {
				return end, nil
			}
			return 0, fmt.Errorf("read %s: %w", path, err)
		}
		if pkt.StreamIndex() != src.Index() {
			ffmpeg.AVPacketUnref(pkt)
			continue
		}
		ffmpeg.AVPacketRescaleTs(pkt, src.TimeBase(), dst.TimeBase())
		pkt.SetPts(pkt.Pts() + offset)
		pkt.SetDts(pkt.Dts() + offset)
		end = max(end, pkt.Pts()+pkt.Duration())
		pkt.SetStreamIndex(dst.Index())
		if _, err := ffmpeg.AVInterleavedWriteFrame(format, pkt); err != nil {
			return 0, fmt.Errorf("write %s: %w", path, err)
		}
		if sound != nil {
			tb := dst.TimeBase()
			if err := sound.until(float64(end) * float64(tb.Num()) / float64(tb.Den())); err != nil {
				return 0, err
			}
		}
	}
}

// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Aubadream

package engine

import (
	"errors"
	"fmt"
	"strings"

	ffmpeg "github.com/linuxmatters/ffmpeg-statigo"
)

// EncodeOptions says what the frames are and what to make of them. Which
// encoder serves which use (a preview, a shot's intermediate, the master)
// is the Python package's choice (aubadream/encode.py); this side encodes.
type EncodeOptions struct {
	Width, Height, FPS int
	// Encoder is an FFmpeg encoder of this build (aubadream-render
	// encoders): hevc_vulkan, h264_vulkan, libx265, libx264, ffv1...
	Encoder string
	// Pix is the pixel format it is fed: yuv420p, yuv444p, nv12, bgr0,
	// rgb0. For a *_vulkan encoder, the format stored on the GPU.
	Pix string
	// Opts are the encoder's own options: crf, preset, qp, x265-params...
	Opts map[string]string
	Out  string
	// Audio is a sound file laid under the video (AAC in MP4, FLAC in MKV),
	// cut where the video ends; empty for none.
	Audio string
}

// yuv says whether the encoder is fed YUV (tagged BT.709) rather than RGB.
func (o EncodeOptions) yuv() bool {
	return strings.HasPrefix(o.Pix, "yuv") || strings.HasPrefix(o.Pix, "nv")
}

// Encoder turns raw RGBA frames (rows top to bottom, what aubadream's
// finish reads back) into a video file, through static FFmpeg.
type Encoder struct {
	opts   EncodeOptions
	format *ffmpeg.AVFormatContext
	codec  *ffmpeg.AVCodecContext
	stream *ffmpeg.AVStream
	frame  *ffmpeg.AVFrame
	packet *ffmpeg.AVPacket
	conv   *converter
	gpu    *uploader // set for a Vulkan Video encoder
	sound  *soundtrack
	pts    int64
}

// NewEncoder opens the output file and the encoder.
func NewEncoder(o EncodeOptions) (*Encoder, error) {
	if o.Width < 2 || o.Height < 2 || o.FPS < 1 {
		return nil, fmt.Errorf("encode needs a width, a height and an fps")
	}
	pixName := ffmpeg.ToCStr(o.Pix)
	pix := ffmpeg.AVGetPixFmt(pixName)
	pixName.Free()
	if pix == ffmpeg.AVPixFmtNone {
		return nil, fmt.Errorf("pixel format %q: unknown", o.Pix)
	}
	ffmpeg.AVLogSetLevel(ffmpeg.AVLogError)
	e := &Encoder{opts: o}
	out := ffmpeg.ToCStr(o.Out)
	defer out.Free()
	if _, err := ffmpeg.AVFormatAllocOutputContext2(&e.format, nil, nil, out); err != nil {
		return nil, fmt.Errorf("output %s: %w", o.Out, err)
	}
	var err error
	if e.conv, err = newConverter(o.Width, o.Height, pix, o.yuv()); err == nil {
		if err = e.open(pix); err == nil {
			err = e.openStream(out, pix)
		}
	}
	if err != nil {
		e.free()
		return nil, err
	}
	return e, nil
}

func (e *Encoder) open(pix ffmpeg.AVPixelFormat) error {
	o := e.opts
	name := ffmpeg.ToCStr(o.Encoder)
	defer name.Free()
	codec := ffmpeg.AVCodecFindEncoderByName(name)
	if codec == nil {
		return fmt.Errorf("this FFmpeg has no %s encoder (aubadream-render encoders lists them)", o.Encoder)
	}
	e.codec = ffmpeg.AVCodecAllocContext3(codec)
	c := e.codec
	c.SetWidth(o.Width)
	c.SetHeight(o.Height)
	c.SetPixFmt(pix)
	c.SetTimeBase(ffmpeg.AVMakeQ(1, o.FPS))
	c.SetFramerate(ffmpeg.AVMakeQ(o.FPS, 1))
	c.SetGopSize(o.FPS * 2)
	c.SetThreadCount(0) // every core, as the ffmpeg command line does (the API's default is one thread)
	if o.yuv() {
		c.SetColorspace(ffmpeg.AVColSpcBt709)
		c.SetColorPrimaries(ffmpeg.AVColPriBt709)
		c.SetColorTrc(ffmpeg.AVColTrcBt709)
		c.SetColorRange(ffmpeg.AVColRangeMpeg)
	}
	if e.format.Oformat().Flags()&ffmpeg.AVFmtGlobalheader != 0 {
		c.SetFlags(c.Flags() | ffmpeg.AVCodecFlagGlobalHeader)
	}
	if strings.HasSuffix(o.Encoder, "_vulkan") {
		gpu, err := newUploader(c, o.Width, o.Height, pix)
		if err != nil {
			return err
		}
		e.gpu = gpu
	}
	var dict *ffmpeg.AVDictionary
	defer ffmpeg.AVDictFree(&dict)
	for k, v := range o.Opts {
		key, value := ffmpeg.ToCStr(k), ffmpeg.ToCStr(v)
		_, err := ffmpeg.AVDictSet(&dict, key, value, 0)
		key.Free()
		value.Free()
		if err != nil {
			return fmt.Errorf("option %s=%s: %w", k, v, err)
		}
	}
	if _, err := ffmpeg.AVCodecOpen2(c, codec, &dict); err != nil {
		return fmt.Errorf("open %s: %w", o.Encoder, err)
	}
	// AVCodecOpen2 takes the options it knows and leaves the rest in dict:
	// a misspelt or foreign option would be dropped and the encoder fall
	// back to its defaults, so what is encoded would not be what was asked.
	var unknown []string
	for entry := ffmpeg.AVDictIterate(dict, nil); entry != nil; entry = ffmpeg.AVDictIterate(dict, entry) {
		unknown = append(unknown, entry.Key().String())
	}
	if len(unknown) > 0 {
		return fmt.Errorf("%s does not know the option(s) %s", o.Encoder, strings.Join(unknown, ", "))
	}
	return nil
}

// Write encodes one RGBA frame (Width x Height x 4 bytes).
func (e *Encoder) Write(rgba []byte) error {
	if len(rgba) != e.opts.Width*e.opts.Height*4 {
		return fmt.Errorf("a frame is %d bytes, not %d", e.opts.Width*e.opts.Height*4, len(rgba))
	}
	if _, err := ffmpeg.AVFrameMakeWritable(e.frame); err != nil {
		return err
	}
	if err := e.conv.fill(rgba, e.frame); err != nil {
		return err
	}
	e.frame.SetPts(e.pts)
	e.pts++
	if e.gpu == nil {
		if err := e.send(e.frame); err != nil {
			return err
		}
	} else {
		hw, err := e.gpu.upload(e.frame)
		if err != nil {
			return err
		}
		err = e.send(hw)
		ffmpeg.AVFrameFree(&hw)
		if err != nil {
			return err
		}
	}
	if e.sound == nil {
		return nil
	}
	return e.sound.until(e.seconds())
}

// seconds is how far the video has gone.
func (e *Encoder) seconds() float64 {
	return float64(e.pts) / float64(e.opts.FPS)
}

func (e *Encoder) send(frame *ffmpeg.AVFrame) error {
	if _, err := ffmpeg.AVCodecSendFrame(e.codec, frame); err != nil {
		return err
	}
	for {
		_, err := ffmpeg.AVCodecReceivePacket(e.codec, e.packet)
		if errors.Is(err, ffmpeg.EAgain) || errors.Is(err, ffmpeg.AVErrorEOF) {
			return nil
		}
		if err != nil {
			return err
		}
		ffmpeg.AVPacketRescaleTs(e.packet, e.codec.TimeBase(), e.stream.TimeBase())
		e.packet.SetStreamIndex(e.stream.Index())
		if _, err := ffmpeg.AVInterleavedWriteFrame(e.format, e.packet); err != nil {
			return err
		}
	}
}

// Close flushes the encoder, writes the file's trailer and frees everything.
func (e *Encoder) Close() error {
	defer e.free()
	if err := e.send(nil); err != nil {
		return err
	}
	if e.sound != nil {
		if err := e.sound.finish(e.seconds()); err != nil {
			return err
		}
	}
	_, err := ffmpeg.AVWriteTrailer(e.format)
	return err
}

func (e *Encoder) free() {
	if e.conv != nil {
		e.conv.free()
		e.conv = nil
	}
	if e.frame != nil {
		ffmpeg.AVFrameFree(&e.frame)
	}
	if e.packet != nil {
		ffmpeg.AVPacketFree(&e.packet)
	}
	if e.codec != nil {
		ffmpeg.AVCodecFreeContext(&e.codec)
	}
	if e.gpu != nil {
		e.gpu.free()
		e.gpu = nil
	}
	if e.sound != nil {
		e.sound.close()
		e.sound = nil
	}
	closeOutput(e.format)
	e.format = nil
}

// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Aubadream

package engine

import (
	"errors"
	"fmt"

	ffmpeg "github.com/linuxmatters/ffmpeg-statigo"
	"github.com/linuxmatters/ffmpeg-statigo/av"
)

const soundRate = 48000

// soundtrack lays an audio file (the sound pipeline's mix, any format FFmpeg
// reads) under the video: decoded, resampled to 48 kHz stereo and cut to
// the encoder's frame size by a filter graph, encoded to AAC (MP4) or FLAC
// (MKV), and written as the video advances so the file stays interleaved.
// It stops where the video stops.
type soundtrack struct {
	in     *av.Input
	src    *ffmpeg.AVStream
	dec    *av.Decoder
	graph  *av.FilterGraph
	enc    *av.Encoder
	out    *ffmpeg.AVStream
	format *ffmpeg.AVFormatContext
	pkt    *ffmpeg.AVPacket
	pts    int64 // samples written
	ended  bool  // the input is read to its end
	cut    int64 // samples past which nothing is written; 0 until the video ends
}

// newSoundtrack adds the audio stream to format; call it before the header.
func newSoundtrack(format *ffmpeg.AVFormatContext, path string) (*soundtrack, error) {
	s := &soundtrack{format: format}
	var err error
	if s.in, err = av.Open(path); err != nil {
		return nil, fmt.Errorf("audio %s: %w", path, err)
	}
	if s.src, err = s.in.BestStream(ffmpeg.AVMediaTypeAudio); err != nil {
		s.close()
		return nil, fmt.Errorf("audio %s: no audio stream: %w", path, err)
	}
	if s.dec, err = av.NewDecoder(s.src); err != nil {
		s.close()
		return nil, fmt.Errorf("audio %s: %w", path, err)
	}
	id := ffmpeg.AVCodecIdFlac
	if name := format.Oformat().Name().String(); name == "mp4" || name == "mov" {
		id = ffmpeg.AVCodecIdAac
	}
	codec := ffmpeg.AVCodecFindEncoder(id)
	if codec == nil {
		s.close()
		return nil, fmt.Errorf("this FFmpeg has no encoder for codec %d", id)
	}
	sampleFmt := codec.SampleFmts().Get(0)
	s.enc, err = av.NewEncoder(codec, func(c *ffmpeg.AVCodecContext) {
		c.SetSampleRate(soundRate)
		c.SetSampleFmt(sampleFmt)
		ffmpeg.AVChannelLayoutDefault(c.ChLayout(), 2)
		c.SetTimeBase(ffmpeg.AVMakeQ(1, soundRate))
		c.SetBitRate(256000)
		if format.Oformat().Flags()&ffmpeg.AVFmtGlobalheader != 0 {
			c.SetFlags(c.Flags() | ffmpeg.AVCodecFlagGlobalHeader)
		}
	})
	if err != nil {
		s.close()
		return nil, fmt.Errorf("audio encoder: %w", err)
	}
	ctx := s.enc.Raw()
	frame := ctx.FrameSize()
	if frame <= 0 {
		frame = 1024 // a variable frame size (FLAC): any size will do
	}
	// the conversion is spelt in the graph (aformat): the sink's own format
	// constraints do not hold here, and the encoder must get exactly its
	// sample format, 48 kHz and stereo, or it reads planes that do not exist
	name := ffmpeg.AVGetSampleFmtName(sampleFmt).String()
	spec := fmt.Sprintf("aresample=%d,aformat=sample_fmts=%s:sample_rates=%d:channel_layouts=stereo,asetnsamples=n=%d:p=0",
		soundRate, name, soundRate, frame)
	if s.graph, err = av.NewAudioFilterGraphFromContext(s.dec.Raw(), spec, sampleFmt, soundRate, nil); err != nil {
		s.close()
		return nil, fmt.Errorf("audio filters: %w", err)
	}
	s.out = ffmpeg.AVFormatNewStream(format, nil)
	if _, err := ffmpeg.AVCodecParametersFromContext(s.out.Codecpar(), ctx); err != nil {
		s.close()
		return nil, err
	}
	s.out.SetTimeBase(ctx.TimeBase())
	s.pkt = ffmpeg.AVPacketAlloc()
	return s, nil
}

// until writes the sound up to seconds into the film: everything the
// filters give for what it reads, so it may run a packet ahead (nothing is
// dropped on the way; only finish cuts).
func (s *soundtrack) until(seconds float64) error {
	limit := int64(seconds * soundRate)
	for s.pts < limit && !s.ended {
		if err := s.in.ReadPacket(s.pkt); err != nil {
			if !errors.Is(err, ffmpeg.AVErrorEOF) {
				return fmt.Errorf("read audio: %w", err)
			}
			s.ended = true
			if err := s.dec.Flush(s.filter); err != nil {
				return err
			}
			if err := s.graph.Push(nil); err != nil {
				return err
			}
			return s.graph.Pull(s.encode)
		}
		if s.pkt.StreamIndex() == s.src.Index() {
			if err := s.dec.Decode(s.pkt, s.filter); err != nil {
				return err
			}
			if err := s.graph.Pull(s.encode); err != nil {
				return err
			}
		}
		ffmpeg.AVPacketUnref(s.pkt)
	}
	return nil
}

func (s *soundtrack) filter(f *ffmpeg.AVFrame) error {
	return s.graph.Push(f)
}

// encode encodes one filtered frame, unless it starts past the cut.
func (s *soundtrack) encode(f *ffmpeg.AVFrame) error {
	if s.cut > 0 && s.pts >= s.cut {
		return nil
	}
	f.SetPts(s.pts)
	s.pts += int64(f.NbSamples())
	return s.enc.Encode(f, s.write)
}

func (s *soundtrack) write(p *ffmpeg.AVPacket) error {
	ffmpeg.AVPacketRescaleTs(p, s.enc.Raw().TimeBase(), s.out.TimeBase())
	p.SetStreamIndex(s.out.Index())
	_, err := ffmpeg.AVInterleavedWriteFrame(s.format, p)
	return err
}

// finish writes the sound up to the video's end, then flushes its encoder.
func (s *soundtrack) finish(seconds float64) error {
	s.cut = int64(seconds * soundRate)
	if err := s.until(seconds); err != nil {
		return err
	}
	return s.enc.Flush(s.write)
}

func (s *soundtrack) close() {
	if s.graph != nil {
		_ = s.graph.Close()
	}
	if s.enc != nil {
		_ = s.enc.Close()
	}
	if s.dec != nil {
		_ = s.dec.Close()
	}
	if s.in != nil {
		_ = s.in.Close()
	}
	if s.pkt != nil {
		ffmpeg.AVPacketFree(&s.pkt)
	}
}

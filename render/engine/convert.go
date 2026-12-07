// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Aubadream

package engine

import (
	"fmt"
	"unsafe"

	ffmpeg "github.com/linuxmatters/ffmpeg-statigo"
)

// bt709 is libswscale's coefficient table for ITU-R BT.709 (its
// ff_yuv2rgb_coeffs[SWS_CS_ITU709]): the matrix an HD file is tagged with,
// so a player decodes the colours the GPU drew.
var bt709 = []int{117489, 138438, 13975, 34925}

// converter turns RGBA rows into the frame an encoder takes: copied as is
// for RGBA and RGB0, through swscale for the rest: YUV (4:2:0, 4:4:4,
// NV12) with the BT.709 matrix, RGB orders (BGR0 for FFV1) as is. The rows go
// through a C-allocated RGBA frame first: swscale reads C memory only.
type converter struct {
	sws  *ffmpeg.SwsContext
	src  *ffmpeg.AVFrame
	w, h int
}

func packed(pix ffmpeg.AVPixelFormat) bool {
	return pix == ffmpeg.AVPixFmtRgba || pix == ffmpeg.AVPixFmtRgb0
}

func newConverter(w, h int, dst ffmpeg.AVPixelFormat, yuv bool) (*converter, error) {
	if packed(dst) {
		return &converter{w: w, h: h}, nil
	}
	flags := int(ffmpeg.SwsBicubic | ffmpeg.SwsAccurateRnd | ffmpeg.SwsFullChrHInt)
	sws := ffmpeg.SwsGetContext(w, h, ffmpeg.AVPixFmtRgba, w, h, dst, flags, nil, nil, nil)
	if sws == nil {
		return nil, fmt.Errorf("swscale: no conversion from RGBA to pixel format %d", dst)
	}
	if yuv {
		// full-range RGB in, limited-range BT.709 YUV out, unit brightness, contrast and saturation
		if _, err := ffmpeg.SwsSetColorspaceDetails(sws, bt709, 1, bt709, 0, 0, 1<<16, 1<<16); err != nil {
			ffmpeg.SwsFreeContext(&sws)
			return nil, fmt.Errorf("swscale colours: %w", err)
		}
	}
	src := ffmpeg.AVFrameAlloc()
	src.SetFormat(int(ffmpeg.AVPixFmtRgba))
	src.SetWidth(w)
	src.SetHeight(h)
	if _, err := ffmpeg.AVFrameGetBuffer(src, 0); err != nil {
		ffmpeg.SwsFreeContext(&sws)
		ffmpeg.AVFrameFree(&src)
		return nil, err
	}
	return &converter{sws: sws, src: src, w: w, h: h}, nil
}

// fill writes the RGBA rows into dst, in dst's pixel format.
func (c *converter) fill(rgba []byte, dst *ffmpeg.AVFrame) error {
	if c.sws == nil {
		copyRows(rgba, dst, c.w, c.h)
		return nil
	}
	copyRows(rgba, c.src, c.w, c.h)
	src := []unsafe.Pointer{c.src.Data().Get(0)}
	srcStride := []int{c.src.Linesize().Get(0)}
	var planes []unsafe.Pointer
	var strides []int
	for i := uintptr(0); i < 4 && dst.Data().Get(i) != nil; i++ {
		planes = append(planes, dst.Data().Get(i))
		strides = append(strides, dst.Linesize().Get(i))
	}
	_, err := ffmpeg.SwsScale(c.sws, src, srcStride, 0, c.h, planes, strides)
	return err
}

func (c *converter) free() {
	if c.sws != nil {
		ffmpeg.SwsFreeContext(&c.sws)
	}
	if c.src != nil {
		ffmpeg.AVFrameFree(&c.src)
	}
}

// copyRows writes w x h RGBA (or RGB0) pixels into the first plane of a
// packed 4-byte frame, row by row: the frame's rows may be padded.
func copyRows(rgba []byte, frame *ffmpeg.AVFrame, w, h int) {
	base := frame.Data().Get(0)
	stride := frame.Linesize().Get(0)
	for y := range h {
		row := unsafe.Slice((*byte)(unsafe.Add(base, y*stride)), w*4)
		copy(row, rgba[y*w*4:(y+1)*w*4])
	}
}

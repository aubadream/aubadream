// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Aubadream

package engine

import (
	"fmt"

	ffmpeg "github.com/linuxmatters/ffmpeg-statigo"
)

// uploader feeds a Vulkan Video encoder (hevc_vulkan, h264_vulkan): the
// only hardware encoders ffmpeg-statigo builds on every platform (NVENC is
// in its Linux libraries only). Each converted frame is copied into a
// frame of the GPU's pool, which the encoder reads.
type uploader struct {
	device *ffmpeg.AVBufferRef
	frames *ffmpeg.AVBufferRef
}

// newUploader opens the Vulkan device and a pool of w x h frames stored as
// sw on the GPU, and hands the pool to the codec context.
func newUploader(c *ffmpeg.AVCodecContext, w, h int, sw ffmpeg.AVPixelFormat) (*uploader, error) {
	u := &uploader{}
	if _, err := ffmpeg.AVHWDeviceCtxCreate(&u.device, ffmpeg.AVHWDeviceTypeVulkan, nil, nil, 0); err != nil {
		return nil, fmt.Errorf("vulkan device: %w", err)
	}
	u.frames = ffmpeg.AVHWFrameCtxAlloc(u.device)
	if u.frames == nil {
		u.free()
		return nil, fmt.Errorf("vulkan frames: allocation failed")
	}
	fc := ffmpeg.ToAVHWFramesContext(u.frames.Data())
	fc.SetFormat(ffmpeg.AVPixFmtVulkan)
	fc.SetSwFormat(sw)
	fc.SetWidth(w)
	fc.SetHeight(h)
	if _, err := ffmpeg.AVHWFrameCtxInit(u.frames); err != nil {
		u.free()
		return nil, fmt.Errorf("vulkan frames (%dx%d): %w", w, h, err)
	}
	c.SetHwFramesCtx(ffmpeg.AVBufferRef_(u.frames))
	c.SetPixFmt(ffmpeg.AVPixFmtVulkan)
	return u, nil
}

// upload copies sw (a converted frame in system memory) to a new GPU
// frame with its timestamp; the caller frees it once it is sent.
func (u *uploader) upload(sw *ffmpeg.AVFrame) (*ffmpeg.AVFrame, error) {
	hw := ffmpeg.AVFrameAlloc()
	if _, err := ffmpeg.AVHWFrameGetBuffer(u.frames, hw, 0); err != nil {
		ffmpeg.AVFrameFree(&hw)
		return nil, fmt.Errorf("vulkan frame: %w", err)
	}
	if _, err := ffmpeg.AVHWFrameTransferData(hw, sw, 0); err != nil {
		ffmpeg.AVFrameFree(&hw)
		return nil, fmt.Errorf("upload to vulkan: %w", err)
	}
	hw.SetPts(sw.Pts())
	return hw, nil
}

func (u *uploader) free() {
	if u.frames != nil {
		ffmpeg.AVBufferUnref(&u.frames)
	}
	if u.device != nil {
		ffmpeg.AVBufferUnref(&u.device)
	}
}

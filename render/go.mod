module github.com/emerickchasse/aubadream/render

go 1.27.4

// The module requires nothing of Aubadream: it is published on its own under
// the GPL (README.md), so nothing proprietary may be linked into it.
// ffmpeg-statigo ships its static FFmpeg libraries outside the module
// proxy: its README asks for a local copy plus `go run ./cmd/download-lib`.
// The local copy is our vendored one (README.md).
require github.com/linuxmatters/ffmpeg-statigo v0.0.0-20261203140259-b0cde6a4e981

replace github.com/linuxmatters/ffmpeg-statigo => ./ffmpeg-statigo

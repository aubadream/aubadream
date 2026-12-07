# aubadream-render

Aubadream's render worker. It encodes the frames a film draws (raw RGBA on
stdin) into a video file, joins the files of shots without re-encoding, and
probes media files, through a static FFmpeg linked by
[ffmpeg-statigo](https://github.com/linuxmatters/ffmpeg-statigo).

```
aubadream-render version | license | encoders | probe <file>
aubadream-render encode --encoder E --pix P [--opt key=value]... [--audio sound] --width W --height H --fps N --out file
aubadream-render concat --out file [--audio sound] <file>...
```

## License

GNU General Public License, version 3 only ([COPYING](COPYING)). It links
FFmpeg built with x264 and x265, which are under the GPL, so it is
distributed under the GPL with its source: this folder. ffmpeg-statigo's Go
binding is MIT. The FFmpeg and encoder sources, their versions and digests
are those ffmpeg-statigo's builder pins (`internal/builder` at the commit
below).

## Build

Needs Go (the version of `go.mod`), git and a C compiler (on Windows, a
MinGW-w64 gcc). The commit is the one `go.mod` requires, the last part of
its version:

```sh
git clone https://github.com/linuxmatters/ffmpeg-statigo
git -C ffmpeg-statigo checkout b0cde6a4e981
(cd ffmpeg-statigo && go run ./cmd/download-lib)    # the static libraries, checked against their SHA-256
CGO_ENABLED=1 go build -trimpath -ldflags=-extldflags=-static ./cmd/aubadream-render
```

`-extldflags=-static` links the compiler's runtime in, so the program runs
on a machine without it (what the published Windows binary is).

The source of each published version is also next to its binary:
`https://api.aubadream.com/releases/<version>/aubadream-render-<version>-source.tar.gz`.

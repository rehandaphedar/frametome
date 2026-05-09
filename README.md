# Introduction

A program to generate spritesheets and WebVTT tracks for video timeline previews.

# Installation

```sh
go install git.sr.ht/~rehandaphedar/frametome@latest
```

`ffmpeg` and `ffprobe` must be in `PATH`.

# Usage

```sh
frametome -input video.mp4 -output tracks/thumbnails
```

Generates the following in `tracks/thumbnails`:
```
index.vtt
sprites_{hash}_001.webp
sprites_{hash}_002.webp
sprites_{hash}_003.webp
...
```

Additional documentation of command line flags can be accessed by running `frametome -h`.

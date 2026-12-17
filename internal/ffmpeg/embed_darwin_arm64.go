package ffmpeg

import _ "embed"

//go:embed binaries/darwin/arm64/ffmpeg
var binary []byte

// Binary returns the embedded FFmpeg executable
func Binary() []byte {
	return binary
}

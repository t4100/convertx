package ffmpeg

import (
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	version, err := Version()
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(version, "ffmpeg version") {
		t.Fatal("unexpected FFmpeg version output")
	}

	t.Log(version)
}


package ffmpeg

import (
    "os"
    "os/exec"
    "path/filepath"
    "testing"
)

func TestConvert(t *testing.T) {
    ffmpegPath, err := Extract()
    if err != nil {
        t.Fatal(err)
    }

    // Automatically cleaned up after the test.
    dir := t.TempDir()

    input := filepath.Join(dir, "input.mkv")
    output := filepath.Join(dir, "output.mp4")

    // Generate a 2-second synthetic video.
    cmd := exec.Command(
        ffmpegPath,
        "-nostdin",
        "-f", "lavfi",
        "-i", "testsrc2=size=320x240:rate=24",
        "-t", "2",
        "-c:v", "libx264",
        "-pix_fmt", "yuv420p",
        input,
    )

    if result, err := cmd.CombinedOutput(); err != nil {
        t.Fatalf("generate video: %v\n%s", err, result)
    }

    // Convert MKV to MP4 using our implementation.
    if err := Convert(input, output); err != nil {
        t.Fatal(err)
    }

    // Check the converted file.
    info, err := os.Stat(output)
    if err != nil {
        t.Fatal(err)
    }

    if info.Size() == 0 {
        t.Fatal("converted video is empty")
    }

    t.Logf("Conversion successful! Output: %d bytes", info.Size())
}

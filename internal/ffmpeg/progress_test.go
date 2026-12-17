
package ffmpeg

import (
    "os/exec"
    "path/filepath"
    "testing"
)

func TestConvertWithProgress(t *testing.T) {
    path, err := Extract()
    if err != nil {
        t.Fatal(err)
    }

    dir := t.TempDir()
    input := filepath.Join(dir, "input.mkv")
    output := filepath.Join(dir, "output.mp4")

    // Generate a 5-second test video.
    cmd := exec.Command(
        path,
        "-nostdin",
        "-f", "lavfi",
        "-i", "testsrc2=size=640x360:rate=30",
        "-t", "5",
        "-c:v", "libx264",
        input,
    )

    if output, err := cmd.CombinedOutput(); err != nil {
        t.Fatalf("generate input: %v\n%s", err, output)
    }

    updates := 0

    err = ConvertWithProgress(
        input,
        output,
        func(p Progress) {
            updates++

            t.Logf(
                "Frame: %s | FPS: %s | Time: %s | Speed: %s | Status: %s",
                p.Frame,
                p.FPS,
                p.OutTime,
                p.Speed,
                p.Status,
            )
        },
    )

    if err != nil {
        t.Fatal(err)
    }

    if updates == 0 {
        t.Fatal("no progress updates received")
    }

    t.Logf("Received %d progress updates", updates)
}

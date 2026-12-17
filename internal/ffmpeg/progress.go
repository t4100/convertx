
package ffmpeg

import (
    "bufio"
    "bytes"
    "fmt"
    "io"
    "os/exec"
    "strings"
)

// Progress represents one FFmpeg progress update.
type Progress struct {
    Frame     string
    FPS       string
    OutTime   string
    Speed     string
    Status    string
}

// ConvertWithProgress runs FFmpeg and reports progress.
func ConvertWithProgress(
    inputPath string,
    outputPath string,
    onProgress func(Progress),
) error {
    path, err := Extract()
    if err != nil {
        return err
    }

    cmd := exec.Command(
        path,
        "-nostdin",
        "-n",
        "-progress", "pipe:1",
        "-nostats",
        "-i", inputPath,
        "-c:v", "libx264",
        "-preset", "medium",
        "-crf", "23",
        "-c:a", "aac",
        outputPath,
    )

    stdout, err := cmd.StdoutPipe()
    if err != nil {
        return err
    }

    var stderr bytes.Buffer
    cmd.Stderr = &stderr

    if err := cmd.Start(); err != nil {
        return err
    }

    scanner := bufio.NewScanner(stdout)
    values := make(map[string]string)

    for scanner.Scan() {
        line := scanner.Text()

        key, value, ok := strings.Cut(line, "=")
        if !ok {
            continue
        }

        values[key] = value

        // Each progress block ends with this field.
        if key == "progress" {
            if onProgress != nil {
                onProgress(Progress{
                    Frame:   values["frame"],
                    FPS:     values["fps"],
                    OutTime: values["out_time"],
                    Speed:   values["speed"],
                    Status:  value,
                })
            }

            clear(values)
        }
    }

    if err := scanner.Err(); err != nil {
        // Reap the child process even when reading fails.
        io.Copy(io.Discard, stdout)
        cmd.Wait()
        return fmt.Errorf("read FFmpeg progress: %w", err)
    }

    if err := cmd.Wait(); err != nil {
        return fmt.Errorf(
            "FFmpeg conversion failed: %w\n%s",
            err,
            stderr.String(),
        )
    }

    return nil
}

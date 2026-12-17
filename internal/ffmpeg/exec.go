package ffmpeg

import (
	"fmt"
	"os/exec"
)

func Version() (string, error) {
	path, err := Extract()
	if err != nil {
		return "", err
	}

	cmd := exec.Command(path, "-version")

	output, err := cmd.CombinedOutput()
	fmt.Println("output", string(output))
	if err != nil {
		return "", fmt.Errorf("ffmpeg execution failed: %w\n%s", err, output)
	}

	return string(output), nil
}

func Convert(inputPath, outputPath string) error {
    path, err := Extract()
    if err != nil {
        return err
    }

    cmd := exec.Command(
        path,
        "-nostdin",
        "-n",
        "-i", inputPath,
        "-c:v", "libx264",
        "-preset", "medium",
        "-crf", "23",
        "-c:a", "aac",
        outputPath,
    )

    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf(
            "video conversion failed: %w\n%s",
            err,
            output,
        )
    }

    return nil
}

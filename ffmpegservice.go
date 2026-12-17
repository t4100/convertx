
package main

import (
    "convertx/internal/ffmpeg"

    "github.com/wailsapp/wails/v3/pkg/application"
)

type FFmpegService struct {
    app *application.App
}

func (s *FFmpegService) GetVersion() (string, error) {
    return ffmpeg.Version()
}

func (s *FFmpegService) ConvertVideo(
    inputPath string,
    outputPath string,
) error {
    return ffmpeg.ConvertWithProgress(
        inputPath,
        outputPath,
        func(p ffmpeg.Progress) {
            s.app.Event.Emit("conversion:progress", map[string]string{
                "frame":   p.Frame,
                "fps":     p.FPS,
                "outTime": p.OutTime,
                "speed":   p.Speed,
                "status":  p.Status,
            })
        },
    )
}

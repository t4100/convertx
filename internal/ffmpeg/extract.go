
package ffmpeg

import (
    "crypto/sha256"
    "fmt"
    "os"
    "path/filepath"
)

// Extract writes the embedded FFmpeg executable to a
// version-specific location in the user's cache directory.
func Extract() (string, error) {
    data := Binary()

    // Identify this exact binary using its SHA-256 hash.
    hash := sha256.Sum256(data)

    cacheDir, err := os.UserCacheDir()
    if err != nil {
        return "", fmt.Errorf("get cache directory: %w", err)
    }

    dir := filepath.Join(
        cacheDir,
        "convertx",
        "ffmpeg",
        fmt.Sprintf("%x", hash[:8]),
    )

    if err := os.MkdirAll(dir, 0700); err != nil {
        return "", fmt.Errorf("create FFmpeg directory: %w", err)
    }

    path := filepath.Join(dir, "ffmpeg")

    // Create a private executable file.
    // O_EXCL prevents overwriting an existing file.
    file, err := os.OpenFile(
        path,
        os.O_WRONLY|os.O_CREATE|os.O_EXCL,
        0700,
    )

    if os.IsExist(err) {
        return path, nil
    }
    if err != nil {
        return "", fmt.Errorf("create FFmpeg executable: %w", err)
    }

    // Remove incomplete files if writing fails.
    success := false
    defer func() {
        file.Close()
        if !success {
            os.Remove(path)
        }
    }()

    if _, err := file.Write(data); err != nil {
        return "", fmt.Errorf("write FFmpeg executable: %w", err)
    }

    if err := file.Sync(); err != nil {
        return "", fmt.Errorf("sync FFmpeg executable: %w", err)
    }

    if err := file.Close(); err != nil {
        return "", fmt.Errorf("close FFmpeg executable: %w", err)
    }

    success = true
    return path, nil
}

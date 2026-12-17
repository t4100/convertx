import { useEffect, useState } from "react";
import { Dialogs, Events } from "@wailsio/runtime";
import { GetVersion, ConvertVideo } from "../bindings/convertx/ffmpegservice";
import "./App.css";

function fileName(path: string) {
  return path.split(/[\\/]/).pop() ?? "";
}

function App() {
  const [ffmpegVersion, setFFmpegVersion] = useState("");
  const [engineError, setEngineError] = useState("");
  const [inputPath, setInputPath] = useState("");
  const [outputPath, setOutputPath] = useState("");
  const [converting, setConverting] = useState(false);
  const [success, setSuccess] = useState(false);
  const [error, setError] = useState("");
  const [encodedTime, setEncodedTime] = useState("");

  useEffect(() => {
    let active = true;
    GetVersion().then((version) => {
      const match = version.match(/ffmpeg version (\S+)/);
      if (active) setFFmpegVersion(match?.[1]?.split("-")[0] ?? "Available");
    }).catch((err) => {
      if (active) setEngineError(String(err));
    });
    return () => { active = false; };
  }, []);

  useEffect(() => {
    return Events.On("conversion:progress", ({ data }) => {
      const time = typeof data?.outTime === "string"
        ? data.outTime.match(/^\d{2,}:\d{2}:\d{2}/)?.[0]
        : undefined;
      if (time) setEncodedTime(time);
    });
  }, []);

  async function selectInput() {
    try {
      const result = await Dialogs.OpenFile({
        Title: "Select a video",
        Filters: [
          { DisplayName: "Video Files", Pattern: "*.mp4;*.mkv;*.mov;*.avi;*.webm" },
          { DisplayName: "All Files", Pattern: "*.*" },
        ],
      });

      if (typeof result === "string" && result) {
        setInputPath(result);
        setOutputPath("");
        setSuccess(false);
        setError("");
      }
    } catch (err) {
      setError(String(err));
    }
  }

  async function selectOutput() {
    try {
      const sourceName = fileName(inputPath).replace(/\.[^.]+$/, "") || "video";
      const result = await Dialogs.SaveFile({
        Title: "Save converted video",
        Filename: sourceName + "-converted.mp4",
        Filters: [{ DisplayName: "MP4 Video", Pattern: "*.mp4" }],
      });

      if (result) {
        setOutputPath(result);
        setSuccess(false);
        setError("");
      }
    } catch (err) {
      setError(String(err));
    }
  }

  async function handleConvert() {
    if (!inputPath || !outputPath || converting) return;

    try {
      setConverting(true);
      setEncodedTime("");
      setSuccess(false);
      setError("");
      await ConvertVideo(inputPath, outputPath);
      setSuccess(true);
    } catch (err) {
      setError(String(err));
    } finally {
      setConverting(false);
    }
  }

  const engineStatus = engineError ? "FFmpeg unavailable" : ffmpegVersion ? "FFmpeg ready" : "Checking FFmpeg";
  const nextStep = !inputPath ? "Choose a source video to begin." : !outputPath ? "Choose where to save your MP4." : "Ready to convert.";

  return (
    <main className="convertx">
      <header className="app-header">
        <div className="brand">
          <span className="brand-icon" aria-hidden="true"><span className="film-icon" /></span>
          ConvertX
        </div>
        <div className="engine-status" data-state={engineError ? "error" : ffmpegVersion ? "ready" : "loading"} role="status">
          <span className="status-dot" aria-hidden="true" />
          {engineStatus}
        </div>
      </header>

      <div className="intro">
        <h1>Convert video</h1>
        <p>Turn a video into an MP4 right on your device.</p>
      </div>

      <div className="workspace">
        <section className="panel source-panel" aria-labelledby="source-title">
          <h2 id="source-title">Source video</h2>
          <div className="source-area" data-selected={Boolean(inputPath)}>
            <span className="source-icon" aria-hidden="true"><span className="film-icon" /></span>
            <strong className="truncate" title={inputPath || undefined}>{fileName(inputPath) || "Select a video"}</strong>
            <span className="source-detail truncate" title={inputPath || undefined}>
              {inputPath || "MP4, MKV, MOV, AVI, WebM"}
            </span>
            <button className="secondary-button" onClick={selectInput} disabled={converting}>
              {inputPath ? "Change video" : "Browse files"}
            </button>
          </div>
        </section>

        <section className="panel output-panel" aria-labelledby="output-title">
          <h2 id="output-title">Output</h2>
          <dl className="output-specs">
            <div><dt>Format</dt><dd>MP4</dd></div>
            <div><dt>Video codec</dt><dd>H.264</dd></div>
          </dl>
          <div className="destination">
            <div className="destination-info">
              <span className="field-label">Save location</span>
              <span className="truncate destination-path" title={outputPath || undefined}>
                {outputPath || "No location selected"}
              </span>
            </div>
            <button className="secondary-button" onClick={selectOutput} disabled={!inputPath || converting} aria-label="Choose save location">
              {outputPath ? "Change" : "Choose"}
            </button>
          </div>
        </section>
      </div>

      <div className="action-bar">
        <div className="action-status" role="status">
          {converting ? (
            <>
              <strong>Converting video…</strong>
              <span>{encodedTime ? `Encoded ${encodedTime} of video` : "Starting FFmpeg"}</span>
            </>
          ) : success ? (
            <>
              <strong className="success-text">Conversion complete</strong>
              <span className="truncate" title={outputPath}>Saved as {fileName(outputPath)}</span>
            </>
          ) : (
            <span>{error ? "Check the error details below." : engineError ? "The conversion engine could not start." : nextStep}</span>
          )}
        </div>
        <button className="convert-button" onClick={handleConvert} disabled={!inputPath || !outputPath || converting || success || Boolean(engineError)}>
          {converting ? <span className="spinner" aria-hidden="true" /> : <span aria-hidden="true">→</span>}
          {converting ? "Converting…" : "Convert to MP4"}
        </button>
      </div>

      {(error || engineError) && (
        <div className="error-message" role="alert">
          <strong>{error ? "Something went wrong" : "FFmpeg could not start"}</strong>
          <pre>{error || engineError}</pre>
        </div>
      )}

      <footer className="app-footer">
        <span>Processed locally</span>
        {ffmpegVersion && ffmpegVersion !== "Available" && <span>FFmpeg {ffmpegVersion}</span>}
      </footer>
    </main>
  );
}

export default App;

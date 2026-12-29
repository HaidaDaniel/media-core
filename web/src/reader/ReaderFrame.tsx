import { useState, type CSSProperties, type ReactNode } from "react";
import { Button } from "../ui";
import type { ReaderSettings } from "./renderer";

const storageKey = "media-core.reader.appearance.v1";
const sizes = [1, 1.15, 1.25, 1.5, 1.75];
const spacings = [1.4, 1.6, 1.8, 2, 2.2];
const widths = [32, 38, 44, 50, 56];
const defaults: ReaderSettings = { theme: "dark", size: 1.15, spacing: 1.8, width: 44 };

function readPreferences(): ReaderSettings {
  try {
    const saved = JSON.parse(localStorage.getItem(storageKey) ?? "{}");
    // Parse only the known presets. No CSS or book identity in device storage.
    return {
      theme: saved.theme === "light" ? "light" : defaults.theme,
      size: sizes.includes(saved.size) ? Number(saved.size) : defaults.size,
      spacing: spacings.includes(saved.spacing) ? Number(saved.spacing) : defaults.spacing,
      width: widths.includes(saved.width) ? Number(saved.width) : defaults.width,
    };
  } catch {
    return defaults;
  }
}

type ReaderFrameChildren = ReactNode | ((settings: ReaderSettings) => ReactNode);

export function ReaderFrame({ children }: { children: ReaderFrameChildren }) {
  const [prefs, setPrefs] = useState(readPreferences);
  const [temporary, setTemporary] = useState(false);

  function save(value: ReaderSettings) {
    setPrefs(value);
    try {
      localStorage.setItem(storageKey, JSON.stringify(value));
      setTemporary(false);
    } catch {
      setTemporary(true);
    }
  }

  const style = {
    maxWidth: prefs.width + "rem",
    "--reading-size": prefs.size + "rem",
    "--reading-spacing": prefs.spacing,
  } as CSSProperties;

  return <section style={style} className="reader" data-theme={prefs.theme}>
    <details className="reader-settings">
      <summary>Reading settings</summary>
      <div>
        <label>Page theme
          <select value={prefs.theme} onChange={e => save({ ...prefs, theme: e.target.value === "light" ? "light" : "dark" })}>
            <option value="dark">Dark</option>
            <option value="light">Light</option>
          </select>
        </label>
        <label>Font size
          <select value={prefs.size} onChange={e => save({ ...prefs, size: Number(e.target.value) })}>
            {sizes.map(size => <option key={size} value={size}>{Math.round(size * 100)}%</option>)}
          </select>
        </label>
        <label>Line spacing
          <select value={prefs.spacing} onChange={e => save({ ...prefs, spacing: Number(e.target.value) })}>
            {spacings.map(spacing => <option key={spacing}>{spacing}</option>)}
          </select>
        </label>
        <label>Text width
          <select value={prefs.width} onChange={e => save({ ...prefs, width: Number(e.target.value) })}>
            {widths.map(width => <option key={width} value={width}>{width} rem</option>)}
          </select>
        </label>
        <Button onClick={() => save(defaults)}>Reset settings</Button>
      </div>
      {temporary && <p role="status">Storage unavailable. Settings apply to this reading session.</p>}
    </details>
    {typeof children === "function" ? children(prefs) : children}
  </section>;
}

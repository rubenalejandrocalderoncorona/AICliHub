"use client";

import { useState } from "react";
import { api } from "@/lib/api";

const TOOLS = [
  { id: "claude",  label: "Claude Code",     color: "var(--hub-claude)" },
  { id: "gemini",  label: "Gemini CLI",       color: "var(--hub-gemini)" },
  { id: "codex",   label: "OpenAI Codex CLI", color: "var(--hub-codex)" },
  { id: "aider",   label: "Aider",            color: "var(--hub-aider)" },
];

interface Props {
  onClose: () => void;
  onStarted: () => void;
}

export function NewSessionModal({ onClose, onStarted }: Props) {
  const [tool, setTool] = useState("claude");
  const [cwd, setCwd] = useState("");
  const [args, setArgs] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const start = async () => {
    setLoading(true);
    setError("");
    try {
      await api.sessions.start({
        tool,
        cwd: cwd || undefined as unknown as string,
        args: args.trim() ? args.trim().split(/\s+/) : [],
      });
      onStarted();
      onClose();
    } catch (e) {
      setError(String(e));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={{
      position: "fixed", inset: 0, zIndex: 100,
      background: "rgba(0,0,0,0.7)",
      display: "flex", alignItems: "center", justifyContent: "center",
    }} onClick={onClose}>
      <div
        onClick={e => e.stopPropagation()}
        style={{
          background: "var(--hub-card)",
          border: "1px solid var(--hub-border-hi)",
          borderRadius: 12,
          padding: "28px 32px",
          width: 420,
          display: "flex",
          flexDirection: "column",
          gap: 20,
          boxShadow: "var(--hub-shadow)",
        }}
      >
        <h2 style={{ fontSize: 16, fontWeight: 700, color: "var(--hub-text)" }}>New Session</h2>

        {/* Tool selector */}
        <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
          <label style={labelStyle}>AI Tool</label>
          <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 8 }}>
            {TOOLS.map(t => (
              <button
                key={t.id}
                onClick={() => setTool(t.id)}
                style={{
                  padding: "10px 12px",
                  borderRadius: 8,
                  border: `1px solid ${tool === t.id ? t.color : "var(--hub-border)"}`,
                  background: tool === t.id ? `${t.color}18` : "var(--hub-surface)",
                  color: tool === t.id ? t.color : "var(--hub-muted)",
                  fontWeight: 600,
                  fontSize: 13,
                  cursor: "pointer",
                  textAlign: "left",
                  transition: "all 0.15s",
                }}
              >
                {t.label}
              </button>
            ))}
          </div>
        </div>

        {/* Working directory */}
        <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
          <label style={labelStyle}>Working Directory</label>
          <input
            type="text"
            value={cwd}
            onChange={e => setCwd(e.target.value)}
            placeholder="/path/to/project (leave blank for current dir)"
            style={inputStyle}
          />
        </div>

        {/* Extra args */}
        <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
          <label style={labelStyle}>Extra Arguments <span style={{ color: "var(--hub-muted)", fontWeight: 400 }}>(optional)</span></label>
          <input
            type="text"
            value={args}
            onChange={e => setArgs(e.target.value)}
            placeholder='e.g. --resume or "my task"'
            style={inputStyle}
          />
        </div>

        {error && <p style={{ fontSize: 12, color: "var(--hub-red)" }}>{error}</p>}

        <div style={{ display: "flex", gap: 10, justifyContent: "flex-end" }}>
          <button onClick={onClose} style={ghostBtnStyle}>Cancel</button>
          <button onClick={start} disabled={loading} style={primaryBtnStyle}>
            {loading ? "Starting…" : "Start Session"}
          </button>
        </div>
      </div>
    </div>
  );
}

const labelStyle: React.CSSProperties = {
  fontSize: 12, fontWeight: 600, color: "var(--hub-text)",
};

const inputStyle: React.CSSProperties = {
  background: "var(--hub-surface)",
  border: "1px solid var(--hub-border-hi)",
  borderRadius: 7,
  color: "var(--hub-text)",
  fontSize: 13,
  padding: "8px 12px",
  outline: "none",
  width: "100%",
};

const primaryBtnStyle: React.CSSProperties = {
  background: "var(--hub-accent)",
  border: "none",
  borderRadius: 7,
  color: "#fff",
  fontSize: 13,
  fontWeight: 600,
  padding: "8px 20px",
  cursor: "pointer",
};

const ghostBtnStyle: React.CSSProperties = {
  background: "transparent",
  border: "1px solid var(--hub-border-hi)",
  borderRadius: 7,
  color: "var(--hub-muted)",
  fontSize: 13,
  padding: "8px 16px",
  cursor: "pointer",
};

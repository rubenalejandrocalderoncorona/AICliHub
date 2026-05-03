"use client";

import { Session, PendingRequest } from "@/lib/api";

const toolColors: Record<string, string> = {
  claude:  "var(--hub-claude)",
  gemini:  "var(--hub-gemini)",
  codex:   "var(--hub-codex)",
  aider:   "var(--hub-aider)",
};

const toolEmoji: Record<string, string> = {
  claude:  "◆",
  gemini:  "✦",
  codex:   "⬡",
  aider:   "⬟",
  generic: "⬤",
};

function StatusDot({ status }: { status: string }) {
  const color =
    status === "running" ? "var(--hub-green)" :
    status === "waiting" ? "var(--hub-yellow)" :
    "var(--hub-muted)";
  return <span style={{ color, fontSize: 8, lineHeight: 1 }}>●</span>;
}

interface Props {
  sessions: Session[];
  pending: PendingRequest[];
  selected: string | null;
  onSelect: (id: string) => void;
  onNew: () => void;
}

export function Sidebar({ sessions, pending, selected, onSelect, onNew }: Props) {
  return (
    <aside style={{
      width: 240,
      minWidth: 240,
      background: "var(--hub-surface)",
      borderRight: "1px solid var(--hub-border)",
      display: "flex",
      flexDirection: "column",
      height: "100%",
      overflow: "hidden",
    }}>
      {/* Header */}
      <div style={{
        padding: "18px 16px 14px",
        borderBottom: "1px solid var(--hub-border)",
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between",
      }}>
        <span style={{ fontWeight: 700, fontSize: 15, color: "var(--hub-accent)", letterSpacing: "-0.02em" }}>
          AICliHub
        </span>
        <button onClick={onNew} title="New session" style={newBtnStyle}>+</button>
      </div>

      {/* Session list */}
      <div style={{ flex: 1, overflowY: "auto", padding: "8px 0" }}>
        {sessions.length === 0 ? (
          <p style={{ padding: "16px", color: "var(--hub-muted)", fontSize: 12, textAlign: "center" }}>
            No active sessions.<br />Click + to start one.
          </p>
        ) : sessions.map(s => {
          const isSelected = s.id === selected;
          const color = toolColors[s.tool] ?? "var(--hub-muted)";
          // Count pending requests that belong to this session by project name
          const sessionPending = pending.filter(p => p.session_id === s.project);
          const pendingCount = sessionPending.length;

          return (
            <button
              key={s.id}
              onClick={() => onSelect(s.id)}
              style={{
                display: "flex",
                alignItems: "center",
                gap: 10,
                width: "100%",
                padding: "9px 14px",
                background: isSelected ? "var(--hub-card)" : "transparent",
                border: "none",
                borderLeft: isSelected ? "2px solid var(--hub-accent)" : "2px solid transparent",
                cursor: "pointer",
                textAlign: "left",
              }}
            >
              <span style={{ color, fontSize: 13, fontWeight: 700, minWidth: 14 }}>
                {toolEmoji[s.tool] ?? "⬤"}
              </span>
              <div style={{ flex: 1, overflow: "hidden" }}>
                <div style={{ display: "flex", alignItems: "center", gap: 5 }}>
                  <StatusDot status={pendingCount > 0 ? "waiting" : s.status} />
                  <span style={{
                    fontSize: 13,
                    fontWeight: 600,
                    color: isSelected ? "var(--hub-text)" : "var(--hub-muted)",
                    whiteSpace: "nowrap",
                    overflow: "hidden",
                    textOverflow: "ellipsis",
                    flex: 1,
                  }}>
                    {s.project}
                  </span>
                  {pendingCount > 0 && (
                    <span style={{
                      background: "var(--hub-yellow)",
                      color: "#000",
                      borderRadius: 999,
                      fontSize: 10,
                      fontWeight: 800,
                      padding: "1px 5px",
                      lineHeight: 1.4,
                      flexShrink: 0,
                    }}>
                      {pendingCount}
                    </span>
                  )}
                </div>
                <div style={{ fontSize: 11, color: "var(--hub-muted)", marginTop: 1 }}>
                  {s.tool} · pid {s.pid}
                </div>
              </div>
            </button>
          );
        })}
      </div>
    </aside>
  );
}

const newBtnStyle: React.CSSProperties = {
  background: "var(--hub-accent)",
  border: "none",
  borderRadius: 6,
  color: "#fff",
  fontSize: 16,
  width: 26,
  height: 26,
  cursor: "pointer",
  display: "flex",
  alignItems: "center",
  justifyContent: "center",
  lineHeight: 1,
};

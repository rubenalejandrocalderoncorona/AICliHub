"use client";

import { PendingRequest } from "@/lib/api";

interface Props {
  pending: PendingRequest[];
  onAction: () => void;
}

export function PendingPanel({ pending, onAction }: Props) {
  async function approve(id: string) {
    await fetch(`/api/pending/${id}/approve`, { method: "POST", cache: "no-store" });
    onAction();
  }

  async function deny(id: string) {
    await fetch(`/api/pending/${id}/deny`, { method: "POST", cache: "no-store" });
    onAction();
  }

  async function approveAll() {
    await fetch(`/api/pending/approve-all`, { method: "POST", cache: "no-store" });
    onAction();
  }

  return (
    <section style={{ display: "flex", flexDirection: "column" }}>
      <div style={{
        display: "flex", alignItems: "center", justifyContent: "space-between",
        padding: "10px 14px", borderBottom: "1px solid var(--hub-border)",
      }}>
        <span style={{ fontSize: 11, fontWeight: 700, color: "var(--hub-muted)", textTransform: "uppercase", letterSpacing: "0.08em" }}>
          Pending {pending.length > 0 && (
            <span style={{ marginLeft: 6, background: "var(--hub-yellow)", color: "#000", borderRadius: 999, padding: "1px 6px", fontSize: 10, fontWeight: 800 }}>
              {pending.length}
            </span>
          )}
        </span>
        {pending.length > 1 && (
          <button onClick={approveAll} style={btn("var(--hub-green)")}>Approve All</button>
        )}
      </div>

      <div style={{ overflowY: "auto", maxHeight: 400 }}>
        {pending.length === 0 ? (
          <p style={{ padding: "12px 14px", color: "var(--hub-muted)", fontSize: 12 }}>Nothing waiting</p>
        ) : pending.map(p => (
          <div key={p.id} style={{ padding: "10px 14px", borderBottom: "1px solid var(--hub-border)", display: "flex", flexDirection: "column", gap: 7 }}>
            {p.session_id && (
              <span style={{ fontSize: 10, color: "var(--hub-accent)", fontWeight: 700 }}>{p.session_id}</span>
            )}
            <div style={{ display: "flex", gap: 6, alignItems: "flex-start" }}>
              <span style={{ color: "var(--hub-yellow)", fontSize: 12 }}>⚠</span>
              <span style={{ fontSize: 12, color: "var(--hub-text)", lineHeight: 1.4, flex: 1, wordBreak: "break-all" }}>{p.prompt}</span>
            </div>
            <div style={{ display: "flex", gap: 6 }}>
              <button onClick={() => approve(p.id)} style={btn("var(--hub-green)")}>Approve</button>
              <button onClick={() => deny(p.id)} style={btn("var(--hub-red)")}>Deny</button>
            </div>
          </div>
        ))}
      </div>
    </section>
  );
}

function btn(color: string): React.CSSProperties {
  return {
    background: "transparent", border: `1px solid ${color}`, borderRadius: 5,
    color, fontSize: 11, fontWeight: 600, padding: "3px 10px", cursor: "pointer",
  };
}

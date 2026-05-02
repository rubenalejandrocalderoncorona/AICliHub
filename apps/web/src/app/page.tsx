"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { Session, PendingRequest, HubConfig, api } from "@/lib/api";
import { Sidebar } from "@/components/Sidebar";
import { TerminalPane } from "@/components/TerminalPane";
import { PendingPanel } from "@/components/PendingPanel";
import { ConfigPanel } from "@/components/ConfigPanel";
import { NewSessionModal } from "@/components/NewSessionModal";

type RightPanel = "pending" | "config";

export default function Home() {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [selected, setSelected] = useState<string | null>(null);
  const [pending, setPending] = useState<PendingRequest[]>([]);
  const [config, setConfig] = useState<HubConfig>({ hookTimeoutSeconds: 300, approveAllActive: false });
  const [rightPanel, setRightPanel] = useState<RightPanel>("pending");
  const [showNewModal, setShowNewModal] = useState(false);
  const pollRef = useRef<ReturnType<typeof setInterval> | null>(null);

  const fetchAll = useCallback(async () => {
    const [s, p, c] = await Promise.allSettled([
      api.sessions.list(),
      api.pending.list(),
      api.config.get(),
    ]);
    if (s.status === "fulfilled") setSessions(s.value);
    if (p.status === "fulfilled") setPending(p.value);
    if (c.status === "fulfilled") setConfig(c.value);
  }, []);

  useEffect(() => {
    fetchAll();
    pollRef.current = setInterval(fetchAll, 2500);
    return () => { if (pollRef.current) clearInterval(pollRef.current); };
  }, [fetchAll]);

  const selectedSession = sessions.find(s => s.id === selected) ?? null;

  return (
    <div style={{
      display: "flex",
      height: "100vh",
      background: "var(--hub-bg)",
      color: "var(--hub-text)",
      overflow: "hidden",
    }}>
      {/* Sidebar — session list */}
      <Sidebar
        sessions={sessions}
        selected={selected}
        onSelect={setSelected}
        onNew={() => setShowNewModal(true)}
      />

      {/* Main — terminal */}
      <div style={{ flex: 1, display: "flex", flexDirection: "column", overflow: "hidden" }}>
        {/* Top bar */}
        <header style={{
          height: 44,
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          padding: "0 16px",
          borderBottom: "1px solid var(--hub-border)",
          background: "var(--hub-surface)",
          gap: 12,
          flexShrink: 0,
        }}>
          <div style={{ fontSize: 13, color: "var(--hub-muted)" }}>
            {selectedSession ? (
              <>
                <span style={{ color: "var(--hub-text)", fontWeight: 600 }}>{selectedSession.project}</span>
                <span style={{ marginLeft: 8 }}>·</span>
                <span style={{ marginLeft: 8 }}>{selectedSession.cwd}</span>
              </>
            ) : (
              <span>No session selected</span>
            )}
          </div>
          <div style={{ display: "flex", gap: 8 }}>
            <TabBtn active={rightPanel === "pending"} onClick={() => setRightPanel("pending")}>
              Pending {pending.length > 0 && (
                <span style={{
                  background: "var(--hub-yellow)",
                  color: "#000",
                  borderRadius: 999,
                  padding: "0 5px",
                  fontSize: 10,
                  fontWeight: 800,
                  marginLeft: 4,
                }}>{pending.length}</span>
              )}
            </TabBtn>
            <TabBtn active={rightPanel === "config"} onClick={() => setRightPanel("config")}>
              Config
            </TabBtn>
          </div>
        </header>

        {/* Terminal */}
        <div style={{ flex: 1, display: "flex", overflow: "hidden" }}>
          <TerminalPane sessionId={selected} />
        </div>
      </div>

      {/* Right panel */}
      <aside style={{
        width: 280,
        minWidth: 280,
        borderLeft: "1px solid var(--hub-border)",
        background: "var(--hub-surface)",
        display: "flex",
        flexDirection: "column",
        overflow: "hidden",
      }}>
        {rightPanel === "pending" ? (
          <PendingPanel pending={pending} onAction={fetchAll} />
        ) : (
          <ConfigPanel config={config} onUpdate={setConfig} />
        )}
      </aside>

      {/* New session modal */}
      {showNewModal && (
        <NewSessionModal
          onClose={() => setShowNewModal(false)}
          onStarted={fetchAll}
        />
      )}
    </div>
  );
}

function TabBtn({ active, onClick, children }: { active: boolean; onClick: () => void; children: React.ReactNode }) {
  return (
    <button
      onClick={onClick}
      style={{
        background: active ? "var(--hub-card)" : "transparent",
        border: active ? "1px solid var(--hub-border-hi)" : "1px solid transparent",
        borderRadius: 6,
        color: active ? "var(--hub-text)" : "var(--hub-muted)",
        fontSize: 12,
        fontWeight: 600,
        padding: "4px 12px",
        cursor: "pointer",
        display: "flex",
        alignItems: "center",
      }}
    >
      {children}
    </button>
  );
}

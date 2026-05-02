"use client";

import { useEffect, useRef } from "react";
import { api } from "@/lib/api";

interface Props {
  sessionId: string | null;
}

export function TerminalPane({ sessionId }: Props) {
  const containerRef = useRef<HTMLDivElement>(null);
  const termRef = useRef<import("@xterm/xterm").Terminal | null>(null);
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    if (!sessionId || !containerRef.current) return;

    let destroyed = false;

    // Lazy-import xterm so it only loads client-side.
    Promise.all([
      import("@xterm/xterm"),
      import("@xterm/addon-fit"),
    ]).then(([{ Terminal }, { FitAddon }]) => {
      if (destroyed) return;

      const term = new Terminal({
        theme: {
          background: "#0a0a0e",
          foreground: "#f0f0f8",
          cursor: "#6c63ff",
          selectionBackground: "rgba(108,99,255,0.3)",
        },
        fontFamily: "\"Cascadia Code\", \"JetBrains Mono\", \"Fira Code\", monospace",
        fontSize: 13,
        lineHeight: 1.4,
        cursorBlink: true,
        allowProposedApi: true,
      });

      const fitAddon = new FitAddon();
      term.loadAddon(fitAddon);
      term.open(containerRef.current!);
      fitAddon.fit();
      termRef.current = term;

      const ws = new WebSocket(api.wsUrl(sessionId));
      wsRef.current = ws;
      ws.binaryType = "arraybuffer";

      ws.onmessage = (e) => {
        const data = e.data instanceof ArrayBuffer
          ? new TextDecoder().decode(e.data)
          : e.data;
        term.write(data);
      };

      term.onData((data) => {
        if (ws.readyState === WebSocket.OPEN) {
          ws.send(data);
        }
      });

      const ro = new ResizeObserver(() => fitAddon.fit());
      ro.observe(containerRef.current!);

      term.onResize(({ rows, cols }) => {
        if (ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({ type: "resize", rows, cols }));
        }
      });

      return () => {
        ro.disconnect();
      };
    });

    return () => {
      destroyed = true;
      wsRef.current?.close();
      wsRef.current = null;
      termRef.current?.dispose();
      termRef.current = null;
    };
  }, [sessionId]);

  if (!sessionId) {
    return (
      <div style={{
        flex: 1,
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        flexDirection: "column",
        gap: 12,
        color: "var(--hub-muted)",
      }}>
        <span style={{ fontSize: 40 }}>⬡</span>
        <p style={{ fontSize: 14 }}>Select a session or start a new one</p>
      </div>
    );
  }

  return (
    <div
      ref={containerRef}
      style={{
        flex: 1,
        background: "var(--hub-bg)",
        overflow: "hidden",
      }}
    />
  );
}

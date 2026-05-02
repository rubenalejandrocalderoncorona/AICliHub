"use client";

import { useState } from "react";
import { HubConfig, api } from "@/lib/api";

interface Props {
  config: HubConfig;
  onUpdate: (cfg: HubConfig) => void;
}

export function ConfigPanel({ config, onUpdate }: Props) {
  const [timeout, setTimeout_] = useState(config.hookTimeoutSeconds);
  const [saving, setSaving] = useState(false);

  const saveTimeout = async () => {
    setSaving(true);
    try {
      const cfg = await api.config.put({ hookTimeoutSeconds: timeout });
      onUpdate(cfg);
    } finally {
      setSaving(false);
    }
  };

  const toggleApproveAll = async () => {
    const cfg = await api.config.toggleApproveAll();
    onUpdate(cfg);
  };

  const approveOn = config.approveAllActive;

  return (
    <section style={{ display: "flex", flexDirection: "column", gap: 0 }}>
      {/* Header */}
      <div style={{
        padding: "10px 14px",
        borderBottom: "1px solid var(--hub-border)",
      }}>
        <span style={{ fontSize: 11, fontWeight: 700, color: "var(--hub-muted)", textTransform: "uppercase", letterSpacing: "0.08em" }}>
          Config
        </span>
      </div>

      <div style={{ padding: "14px", display: "flex", flexDirection: "column", gap: 16 }}>

        {/* Approve-All toggle */}
        <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
          <label style={{ fontSize: 12, fontWeight: 600, color: "var(--hub-text)" }}>
            Auto-Approve All
          </label>
          <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
            <button
              onClick={toggleApproveAll}
              style={{
                position: "relative",
                width: 44,
                height: 24,
                borderRadius: 12,
                border: "none",
                background: approveOn ? "var(--hub-green)" : "var(--hub-card-2)",
                cursor: "pointer",
                transition: "background 0.2s",
                padding: 0,
              }}
            >
              <span style={{
                position: "absolute",
                top: 3,
                left: approveOn ? 22 : 3,
                width: 18,
                height: 18,
                borderRadius: "50%",
                background: "#fff",
                transition: "left 0.2s",
              }} />
            </button>
            <span style={{
              fontSize: 12,
              fontWeight: 600,
              color: approveOn ? "var(--hub-green)" : "var(--hub-muted)",
            }}>
              {approveOn ? "ON — all requests auto-approved" : "OFF — manual approval"}
            </span>
          </div>
          <p style={{ fontSize: 11, color: "var(--hub-muted)", lineHeight: 1.5 }}>
            When ON, every permission request is silently approved without a notification — for all running sessions simultaneously.
          </p>
        </div>

        {/* Timeout slider */}
        <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
          <label style={{ fontSize: 12, fontWeight: 600, color: "var(--hub-text)" }}>
            Hook Timeout: <span style={{ color: "var(--hub-accent)", fontVariantNumeric: "tabular-nums" }}>{timeout}s</span>
          </label>
          <input
            type="range"
            min={10}
            max={600}
            step={10}
            value={timeout}
            onChange={e => setTimeout_(Number(e.target.value))}
            style={{ accentColor: "var(--hub-accent)", width: "100%" }}
          />
          <div style={{ display: "flex", justifyContent: "space-between", fontSize: 10, color: "var(--hub-muted)" }}>
            <span>10s</span>
            <span>5 min</span>
            <span>600s</span>
          </div>
          <button
            onClick={saveTimeout}
            disabled={saving || timeout === config.hookTimeoutSeconds}
            style={{
              background: "var(--hub-accent)",
              border: "none",
              borderRadius: 6,
              color: "#fff",
              fontSize: 12,
              fontWeight: 600,
              padding: "6px 14px",
              cursor: saving ? "wait" : "pointer",
              opacity: timeout === config.hookTimeoutSeconds ? 0.4 : 1,
              alignSelf: "flex-start",
            }}
          >
            {saving ? "Saving…" : "Save Timeout"}
          </button>
          <p style={{ fontSize: 11, color: "var(--hub-muted)", lineHeight: 1.5 }}>
            How long Claude waits for a hook response before auto-denying.
          </p>
        </div>
      </div>
    </section>
  );
}

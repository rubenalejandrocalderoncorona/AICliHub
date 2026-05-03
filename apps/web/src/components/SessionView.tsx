"use client";

import { useEffect, useState } from "react";
import { api, MemPrompt, MemSummary } from "@/lib/api";

const LIMIT_OPTIONS = [10, 20, 50, 100] as const;
type Limit = typeof LIMIT_OPTIONS[number];
type Tab = "prompts" | "summaries";

interface Props {
  project: string;
}

export function SessionView({ project }: Props) {
  const [tab, setTab] = useState<Tab>("prompts");
  const [limit, setLimit] = useState<Limit>(20);
  const [prompts, setPrompts] = useState<MemPrompt[]>([]);
  const [summaries, setSummaries] = useState<MemSummary[]>([]);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);

    const fetch = tab === "prompts"
      ? api.mem.prompts(project, limit)
      : api.mem.summaries(project, limit);

    fetch.then(res => {
      if (cancelled) return;
      if (tab === "prompts") setPrompts((res as any).items);
      else setSummaries((res as any).items);
      setHasMore((res as any).hasMore);
    }).catch(err => {
      if (!cancelled) setError(String(err));
    }).finally(() => {
      if (!cancelled) setLoading(false);
    });

    return () => { cancelled = true; };
  }, [project, tab, limit]);

  return (
    <div style={{ display: "flex", flexDirection: "column", height: "100%", overflow: "hidden" }}>
      {/* Tab + limit bar */}
      <div style={{
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between",
        padding: "8px 14px",
        borderBottom: "1px solid var(--hub-border)",
        gap: 8,
        flexShrink: 0,
      }}>
        <div style={{ display: "flex", gap: 4 }}>
          {(["prompts", "summaries"] as Tab[]).map(t => (
            <button
              key={t}
              onClick={() => setTab(t)}
              style={{
                background: tab === t ? "var(--hub-card)" : "transparent",
                border: tab === t ? "1px solid var(--hub-border-hi)" : "1px solid transparent",
                borderRadius: 5,
                color: tab === t ? "var(--hub-text)" : "var(--hub-muted)",
                fontSize: 11,
                fontWeight: 600,
                padding: "3px 10px",
                cursor: "pointer",
                textTransform: "capitalize",
              }}
            >
              {t}
            </button>
          ))}
        </div>
        <select
          value={limit}
          onChange={e => setLimit(Number(e.target.value) as Limit)}
          style={{
            background: "var(--hub-card)",
            border: "1px solid var(--hub-border)",
            borderRadius: 5,
            color: "var(--hub-text)",
            fontSize: 11,
            padding: "3px 6px",
            cursor: "pointer",
          }}
        >
          {LIMIT_OPTIONS.map(n => (
            <option key={n} value={n}>{n} messages</option>
          ))}
        </select>
      </div>

      {/* Content */}
      <div style={{ flex: 1, overflowY: "auto", padding: "6px 0" }}>
        {loading && (
          <p style={{ padding: "12px 14px", color: "var(--hub-muted)", fontSize: 12 }}>Loading…</p>
        )}
        {error && (
          <p style={{ padding: "12px 14px", color: "var(--hub-red)", fontSize: 12 }}>
            {error.includes("502") || error.includes("unavailable")
              ? "Memory viewer offline (port 37777)"
              : error}
          </p>
        )}
        {!loading && !error && tab === "prompts" && (
          prompts.length === 0
            ? <p style={{ padding: "12px 14px", color: "var(--hub-muted)", fontSize: 12 }}>No prompts yet</p>
            : prompts.map(p => <PromptRow key={p.id} item={p} />)
        )}
        {!loading && !error && tab === "summaries" && (
          summaries.length === 0
            ? <p style={{ padding: "12px 14px", color: "var(--hub-muted)", fontSize: 12 }}>No summaries yet</p>
            : summaries.map(s => <SummaryRow key={s.id} item={s} />)
        )}
        {!loading && hasMore && (
          <p style={{ padding: "8px 14px", color: "var(--hub-muted)", fontSize: 11, textAlign: "center" }}>
            Showing last {limit} — increase limit to see more
          </p>
        )}
      </div>
    </div>
  );
}

function PromptRow({ item }: { item: MemPrompt }) {
  const date = new Date(item.created_at).toLocaleString(undefined, {
    month: "short", day: "numeric", hour: "2-digit", minute: "2-digit",
  });
  return (
    <div style={{
      padding: "10px 14px",
      borderBottom: "1px solid var(--hub-border)",
    }}>
      <div style={{ display: "flex", justifyContent: "space-between", marginBottom: 5 }}>
        <span style={{ fontSize: 10, color: "var(--hub-accent)", fontWeight: 700 }}>
          #{item.prompt_number}
        </span>
        <span style={{ fontSize: 10, color: "var(--hub-muted)" }}>{date}</span>
      </div>
      <p style={{
        fontSize: 12,
        color: "var(--hub-text)",
        margin: 0,
        lineHeight: 1.5,
        whiteSpace: "pre-wrap",
        wordBreak: "break-word",
      }}>
        {item.prompt_text}
      </p>
    </div>
  );
}

function SummaryRow({ item }: { item: MemSummary }) {
  const [open, setOpen] = useState(false);
  const date = new Date(item.created_at).toLocaleString(undefined, {
    month: "short", day: "numeric", hour: "2-digit", minute: "2-digit",
  });
  return (
    <div style={{
      padding: "10px 14px",
      borderBottom: "1px solid var(--hub-border)",
    }}>
      <div
        onClick={() => setOpen(o => !o)}
        style={{ cursor: "pointer", display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: 8 }}
      >
        <p style={{ fontSize: 12, color: "var(--hub-text)", margin: 0, lineHeight: 1.4, fontWeight: 600, flex: 1 }}>
          {item.request}
        </p>
        <div style={{ display: "flex", flexDirection: "column", alignItems: "flex-end", gap: 2, flexShrink: 0 }}>
          <span style={{ fontSize: 10, color: "var(--hub-muted)" }}>{date}</span>
          <span style={{ fontSize: 10, color: "var(--hub-accent)" }}>{open ? "▲" : "▼"}</span>
        </div>
      </div>
      {open && (
        <div style={{ marginTop: 8, display: "flex", flexDirection: "column", gap: 6 }}>
          {[
            ["Investigated", item.investigated],
            ["Learned", item.learned],
            ["Completed", item.completed],
            ["Next steps", item.next_steps],
          ].filter(([, v]) => v).map(([label, value]) => (
            <div key={label}>
              <div style={{ fontSize: 10, fontWeight: 700, color: "var(--hub-muted)", textTransform: "uppercase", marginBottom: 2 }}>
                {label}
              </div>
              <p style={{ fontSize: 11, color: "var(--hub-text)", margin: 0, lineHeight: 1.5, whiteSpace: "pre-wrap" }}>
                {value}
              </p>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

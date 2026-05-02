const BASE = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8766";

export type ToolStatus = "running" | "waiting" | "stopped";

export interface Session {
  id: string;
  tool: string;
  cwd: string;
  project: string;
  status: ToolStatus;
  pid: number;
  tty?: string;
  started_at: string;
}

export interface PendingRequest {
  id: string;
  session_id?: string;
  type: "permission" | "question";
  prompt: string;
  options?: string[];
  fifo_path: string;
  expires_at: string;
}

export interface HubConfig {
  hookTimeoutSeconds: number;
  approveAllActive: boolean;
}

async function req<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, { ...init, cache: "no-store" });
  if (!res.ok) throw new Error(`${res.status} ${res.statusText}`);
  if (res.status === 204) return undefined as T;
  return res.json();
}

export const api = {
  sessions: {
    list: () => req<Session[]>("/api/sessions"),
    get: (id: string) => req<Session>(`/api/sessions/${id}`),
    start: (body: { tool: string; cwd: string; args?: string[] }) =>
      req<Session>("/api/sessions", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      }),
    kill: (id: string) => req<void>(`/api/sessions/${id}`, { method: "DELETE" }),
  },
  pending: {
    list: () => req<PendingRequest[]>("/api/pending"),
    approve: (id: string) => req<void>(`/api/pending/${id}/approve`, { method: "POST" }),
    deny: (id: string) => req<void>(`/api/pending/${id}/deny`, { method: "POST" }),
    approveAll: () => req<void>("/api/pending/approve-all", { method: "POST" }),
  },
  config: {
    get: () => req<HubConfig>("/api/config"),
    put: (cfg: Partial<HubConfig>) =>
      req<HubConfig>("/api/config", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(cfg),
      }),
    toggleApproveAll: () => req<HubConfig>("/api/config/toggle-approve-all", { method: "POST" }),
  },
  wsUrl: (sessionId: string) =>
    `${BASE.replace(/^http/, "ws")}/api/sessions/${sessionId}/ws`,
};

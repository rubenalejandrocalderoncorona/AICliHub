const BASE = "http://localhost:8766"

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

export interface MemPrompt {
  id: number;
  content_session_id: string;
  project: string;
  platform_source: string;
  prompt_number: number;
  prompt_text: string;
  created_at: string;
  created_at_epoch: number;
}

export interface MemSummary {
  id: number;
  session_id: string;
  platform_source: string;
  request: string;
  investigated: string;
  learned: string;
  completed: string;
  next_steps: string;
  project: string;
  created_at: string;
  created_at_epoch: number;
}

export interface MemListResponse<T> {
  items: T[];
  hasMore: boolean;
  offset: number;
  limit: number;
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
  mem: {
    prompts: (project: string, limit: number) =>
      req<MemListResponse<MemPrompt>>(`/api/mem/prompts?project=${encodeURIComponent(project)}&limit=${limit}`),
    summaries: (project: string, limit: number) =>
      req<MemListResponse<MemSummary>>(`/api/mem/summaries?project=${encodeURIComponent(project)}&limit=${limit}`),
  },
  wsUrl: (sessionId: string) =>
    `ws://localhost:8766/api/sessions/${sessionId}/ws`,
};

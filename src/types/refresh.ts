export type RefreshJobStatus = "running" | "done" | "failed";

export type RefreshPlatformStatus =
  | "pending"
  | "running"
  | "success"
  | "failed";

export interface RefreshLogEntry {
  time: string;
  message: string;
}

export interface RefreshPlatformProgress {
  platform: string;
  status: RefreshPlatformStatus;
  startedAt?: string;
  finishedAt?: string;
  durationMs?: number;
  projects?: number;
  builds?: number;
  error?: string;
  logs: RefreshLogEntry[];
}

export interface RefreshJob {
  id: string;
  status: RefreshJobStatus;
  startedAt: string;
  finishedAt?: string;
  platforms: RefreshPlatformProgress[];
}

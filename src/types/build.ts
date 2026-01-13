export type BuildStatus = "success" | "failure" | "running" | "pending";

export type Platform = "Github" | "CNB" | "Vercel" | "Cloudflare";

export interface Build {
  id: string;
  link: string;
  platform: Platform;
  repository: string;
  branch: string;
  status: BuildStatus;
  timestamp: Date;
  duration: number; // in ms
  commit?: string;
}

export interface Project {
  id: string;
  link: string;
  name: string;
  platform: Platform;
  repository: string;
  latestBuild: Build;
  recentBuilds: Build[];
  avgDuration: number;
  successRate: number;
}

export interface ProjectList {
  projects: Project[];
  lastModified: string;
}

export interface ProjectStats {
  success: number;
  failure: number;
  running: number;
  pending: number;
  successRate: number;
}

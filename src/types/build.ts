export type BuildStatus = "success" | "failure" | "running" | "pending";

export type Platform = "github" | "cnb" | "vercel" | "cloudflare";

export interface Build {
  id: string;
  platform: Platform;
  repository: string;
  branch: string;
  status: BuildStatus;
  timestamp: Date;
  duration: number; // in seconds
  commit?: string;
  author?: string;
}

export interface Project {
  id: string;
  name: string;
  platform: Platform;
  repository: string;
  branch: string;
  latestBuild: Build;
  recentBuilds: Build[];
  averageDuration: number;
  successRate: number;
}

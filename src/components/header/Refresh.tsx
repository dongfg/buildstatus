"use client";

import { RefreshCw } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { getRefreshProgress, useProjectsData } from "@/hooks/useProjectsData";
import type { RefreshJob } from "@/types/refresh";
import RefreshModal from "./RefreshModal";

const initialPlatforms = ["CNB", "Github", "Vercel", "Cloudflare"] as const;

function createJobId() {
  if (typeof crypto !== "undefined" && "randomUUID" in crypto) {
    return crypto.randomUUID();
  }
  return `${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

export default function Refresh() {
  const [refreshing, setRefresh] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [jobId, setJobId] = useState<string | null>(null);
  const [job, setJob] = useState<RefreshJob | null>(null);
  const inFlight = useRef(false);
  const { manualRefresh } = useProjectsData();

  useEffect(() => {
    if (!jobId || !refreshing) {
      return;
    }
    let cancelled = false;
    let timer: ReturnType<typeof setTimeout> | undefined;

    const poll = async () => {
      try {
        const progress = await getRefreshProgress(jobId);
        if (cancelled) {
          return;
        }
        setJob(progress);
        if (progress.status === "running") {
          timer = setTimeout(poll, 600);
        }
      } catch {
        if (cancelled) {
          return;
        }
        timer = setTimeout(poll, 1000);
      }
    };

    poll();
    return () => {
      cancelled = true;
      if (timer) {
        clearTimeout(timer);
      }
    };
  }, [jobId, refreshing]);

  const handleRefresh = async () => {
    if (inFlight.current) {
      return;
    }
    inFlight.current = true;
    setError(null);
    setRefresh(true);

    const id = createJobId();
    const now = new Date().toISOString();
    setJobId(id);
    setJob({
      id,
      status: "running",
      startedAt: now,
      platforms: initialPlatforms.map((platform) => ({
        platform,
        status: "pending",
        logs: [{ time: now, message: "等待刷新" }],
      })),
    });

    try {
      await manualRefresh(id);
      try {
        setJob(await getRefreshProgress(id));
      } catch {
        // 保留当前进度状态即可
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "刷新失败");
      setJob((current) =>
        current ? { ...current, status: "failed" } : current,
      );
      try {
        setJob(await getRefreshProgress(id));
      } catch {
        // 保留错误提示即可
      }
    } finally {
      inFlight.current = false;
      setRefresh(false);
    }
  };

  const handleClose = () => {
    if (refreshing) {
      return;
    }
    setJobId(null);
    setJob(null);
    setError(null);
  };

  return (
    <>
      <button
        type="button"
        className="btn"
        disabled={refreshing}
        aria-busy={refreshing}
        onClick={handleRefresh}
      >
        <RefreshCw className={`w-4 h-4 ${refreshing ? "animate-spin" : ""}`} />
        Refresh
      </button>
      {job ? (
        <RefreshModal
          job={job}
          refreshing={refreshing}
          error={error}
          onClose={handleClose}
        />
      ) : null}
    </>
  );
}

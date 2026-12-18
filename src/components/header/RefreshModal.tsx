"use client";

import { CheckCircle2, Clock3, Loader2, XCircle } from "lucide-react";
import PlatformIcon from "@/components/project/PlatformIcon";
import type { Platform } from "@/types/build";
import type { RefreshJob, RefreshPlatformProgress } from "@/types/refresh";

interface RefreshModalProps {
  job: RefreshJob | null;
  refreshing: boolean;
  error: string | null;
  onClose: () => void;
}

const statusConfig = {
  pending: { label: "等待中", icon: Clock3, className: "text-base-content/50" },
  running: { label: "刷新中", icon: Loader2, className: "text-primary" },
  success: { label: "完成", icon: CheckCircle2, className: "text-success" },
  failed: { label: "失败", icon: XCircle, className: "text-error" },
} as const;

function formatLogTime(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "";
  }
  return date.toLocaleTimeString("zh-CN", { hour12: false });
}

function formatDuration(ms?: number) {
  if (!ms && ms !== 0) {
    return "";
  }
  if (ms < 1000) {
    return `${ms}ms`;
  }
  return `${(ms / 1000).toFixed(1)}s`;
}

function PlatformRow({ progress }: { progress: RefreshPlatformProgress }) {
  const status = statusConfig[progress.status] ?? statusConfig.pending;
  const StatusIcon = status.icon;
  const isRunning = progress.status === "running";

  return (
    <div className="rounded-box border border-base-300 p-3">
      <div className="flex items-center justify-between gap-3">
        <PlatformIcon platform={progress.platform as Platform} />
        <span
          className={`flex items-center gap-1.5 text-xs font-medium ${status.className}`}
        >
          <StatusIcon
            className={`w-4 h-4 ${isRunning ? "animate-spin" : ""}`}
          />
          {status.label}
        </span>
      </div>

      {progress.logs?.length ? (
        <ul className="mt-2 max-h-32 space-y-1 overflow-y-auto font-mono text-xs text-base-content/70">
          {progress.logs.map((log, index) => (
            <li key={`${log.time}-${index}`} className="flex gap-2">
              <span className="shrink-0 opacity-60">
                {formatLogTime(log.time)}
              </span>
              <span>{log.message}</span>
            </li>
          ))}
        </ul>
      ) : null}

      {progress.status === "success" ? (
        <p className="mt-2 text-xs text-base-content/60">
          共 {progress.projects ?? 0} 个项目
          {progress.builds ? `，${progress.builds} 条构建记录` : ""}
          {progress.durationMs !== undefined
            ? ` · 耗时 ${formatDuration(progress.durationMs)}`
            : ""}
        </p>
      ) : null}

      {progress.error ? (
        <p className="mt-2 text-xs text-error">{progress.error}</p>
      ) : null}
    </div>
  );
}

export default function RefreshModal({
  job,
  refreshing,
  error,
  onClose,
}: RefreshModalProps) {
  const title = refreshing
    ? "正在刷新"
    : job?.status === "failed"
      ? "刷新失败"
      : "刷新完成";

  return (
    <div
      className="modal modal-open"
      role="dialog"
      aria-modal="true"
      aria-labelledby="refresh-modal-title"
    >
      <div className="modal-box max-w-2xl max-h-[85vh]">
        <div className="mb-4 flex items-center gap-2">
          {refreshing ? (
            <Loader2 className="w-5 h-5 animate-spin text-primary" />
          ) : job?.status === "failed" ? (
            <XCircle className="w-5 h-5 text-error" />
          ) : (
            <CheckCircle2 className="w-5 h-5 text-success" />
          )}
          <h3 id="refresh-modal-title" className="text-lg font-bold">
            {title}
          </h3>
        </div>

        {error ? (
          <div role="alert" className="alert alert-error mb-3 text-sm">
            {error}
          </div>
        ) : null}

        <div className="space-y-3">
          {(job?.platforms ?? []).map((progress) => (
            <PlatformRow key={progress.platform} progress={progress} />
          ))}
        </div>

        <div className="modal-action">
          <button
            type="button"
            className="btn"
            disabled={refreshing}
            onClick={onClose}
          >
            关闭
          </button>
        </div>
      </div>
    </div>
  );
}

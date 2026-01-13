"use client";
import { CheckCircle2, Clock, Loader2, XCircle } from "lucide-react";
import { useProjectsData } from "@/hooks/useProjectsData";
import { formatTimeAgo } from "../project/BuildHistory";

export default function Stats() {
  const { stats, lastModified } = useProjectsData();
  const lastModifiedAgo = lastModified
    ? formatTimeAgo(new Date(lastModified))
    : "";
  return (
    <div className="stats shadow w-full">
      <div className="stat">
        <div className="stat-figure text-success">
          <CheckCircle2 className="w-5 h-5" />
        </div>
        <div className="stat-title">Success</div>
        <div className="stat-value text-success">{stats.success}</div>
      </div>

      <div className="stat">
        <div className="stat-figure text-error">
          <XCircle className="w-5 h-5" />
        </div>
        <div className="stat-title">Failure</div>
        <div className="stat-value text-error">{stats.failure}</div>
      </div>

      <div className="stat">
        <div className="stat-figure text-warning">
          <Loader2
            className={`w-5 h-5 ${stats.running > 0 ? "animate-spin" : ""}`}
          />
        </div>
        <div className="stat-title">Running</div>
        <div className="stat-value text-warning">{stats.running}</div>
      </div>

      <div className="stat">
        <div className="stat-figure text-neutral">
          <Clock className="w-5 h-5" />
        </div>
        <div className="stat-title">Pending</div>
        <div className="stat-value">{stats.pending}</div>
      </div>

      <div className="stat">
        <div className="stat-value">{stats.successRate}%</div>
        <div className="stat-title">Success Rate</div>
      </div>

      {lastModifiedAgo ? (
        <div className="stat">
          <div className="stat-value">{lastModifiedAgo}</div>
          <div className="stat-title">Last Modified</div>
        </div>
      ) : undefined}
    </div>
  );
}

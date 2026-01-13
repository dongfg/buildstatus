import {
  CheckCircle2,
  Clock,
  ExternalLink,
  Loader2,
  XCircle,
} from "lucide-react";
import type { BuildStatus } from "@/types/build";

interface StatusBadgeProps {
  status: BuildStatus;
  showLabel?: boolean;
  size?: "sm" | "md";
}

const statusConfig: Record<
  BuildStatus,
  {
    icon: typeof CheckCircle2;
    label: string;
    className: string;
  }
> = {
  success: {
    icon: CheckCircle2,
    label: "成功",
    className: "bg-success/20 text-success",
  },
  failure: {
    icon: XCircle,
    label: "失败",
    className: "bg-error/20 text-error",
  },
  running: {
    icon: Loader2,
    label: "运行中",
    className: "bg-warning/20 text-warning",
  },
  pending: {
    icon: Clock,
    label: "等待中",
    className: "bg-neutral",
  },
};

export default function StatusBadge({
  status,
  showLabel = true,
  size = "md",
}: StatusBadgeProps) {
  const config = statusConfig[status];
  const Icon = config?.icon || Clock;
  const iconSize = size === "sm" ? "w-3 h-3" : "w-3.5 h-3.5";

  return (
    <div
      className={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-medium ${config?.className} absolute top-4 right-4`}
    >
      <Icon
        className={`${iconSize} ${status === "running" ? "animate-spin" : ""}`}
      />
      {showLabel && <span>{config?.label || "EMPTY"}</span>}
    </div>
  );
}

export const StatusDot = ({ status }: { status: BuildStatus }) => {
  const colorMap: Record<BuildStatus, string> = {
    success: "bg-success",
    failure: "bg-error",
    running: "bg-warning",
    pending: "bg-neutral",
  };

  return (
    <div className={`pulse-dot ${status}`}>
      <div className={`w-2 h-2 rounded-full ${colorMap[status]}`} />
    </div>
  );
};

export const StatuLink = ({
  status,
  link,
  text,
}: {
  status: BuildStatus;
  link?: string;
  text?: string;
}) => {
  const colorMap: Record<BuildStatus, string> = {
    success: "link link-success",
    failure: "link link-error",
    running: "link link-warning",
    pending: "link",
  };

  return (
    <div className="flex justify-center items-center ml-auto">
      <ExternalLink className="w-3 h-3" />
      <a
        className={`${colorMap[status]} link-hover text-sm ml-2`}
        href={link}
        target="_blank"
        rel="noreferrer"
      >
        {text}
      </a>
    </div>
  );
};

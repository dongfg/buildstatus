import type { Build } from "@/types/build";

type BuildHistoryProps = {
  builds: Build[];
};

export const BuildHistory = ({ builds }: BuildHistoryProps) => {
  return (
    <div className="flex items-end gap-1 h-6">
      {builds.map((b) => (
        <div
          key={b.id}
          className={`w-2 rounded-sm ${b.status === "success" ? "bg-success" : "bg-error"} transition-all duration-200 hover:opacity-80`}
          style={{ height: `${b.status === "success" ? "100%" : "40%"}` }}
          title={`${b.timestamp} ${b.commit}`}
        />
      ))}
    </div>
  );
};

export const formatDuration = (ms: number): string => {
  if (ms < 0) return "0s";

  const totalSeconds = Math.floor(ms / 1000);
  const minutes = Math.floor(totalSeconds / 60);
  const seconds = totalSeconds % 60;

  // 如果没有分钟，只显示秒
  if (minutes === 0) {
    return `${seconds}s`;
  }

  return `${minutes}m${seconds}s`;
};

export const formatTimeAgo = (date: Date): string => {
  const now = new Date();
  const diffMs = now.getTime() - date.getTime();
  const diffMins = Math.floor(diffMs / 60000);
  const diffHours = Math.floor(diffMs / 3600000);
  const diffDays = Math.floor(diffMs / 86400000);

  // 刚刚 -> Just now
  if (diffMins < 1) return "just now";

  // 分钟前
  if (diffMins < 60) {
    return diffMins === 1 ? "1 min ago" : `${diffMins} mins ago`;
  }

  // 小时前
  if (diffHours < 24) {
    return diffHours === 1 ? "1 hour ago" : `${diffHours} hours ago`;
  }

  // 天前
  return diffDays === 1 ? "yesterday" : `${diffDays} days ago`;
};

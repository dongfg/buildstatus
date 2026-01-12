export const BuildHistory = () => {
  return (
    <div className="flex items-end gap-1 h-6">
      {Array.from({ length: 8 }, (_, index) =>
        String.fromCharCode(65 + index),
      ).map((c, idx) => (
        <div
          key={c}
          className={`w-2 rounded-sm ${idx % 4 === 0 ? "bg-error" : "bg-success"} transition-all duration-200 hover:opacity-80`}
          style={{ height: `${idx % 4 === 0 ? "40%" : "100%"}` }}
          title={`tooltips`}
        />
      ))}
    </div>
  );
};

export const formatDuration = (seconds: number): string => {
  if (seconds < 60) return `${seconds}秒`;
  const mins = Math.floor(seconds / 60);
  const secs = seconds % 60;
  return secs > 0 ? `${mins}分${secs}秒` : `${mins}分`;
};

export const formatTimeAgo = (date: Date): string => {
  const now = new Date();
  const diffMs = now.getTime() - date.getTime();
  const diffMins = Math.floor(diffMs / 60000);
  const diffHours = Math.floor(diffMs / 3600000);
  const diffDays = Math.floor(diffMs / 86400000);

  if (diffMins < 1) return "刚刚";
  if (diffMins < 60) return `${diffMins}分钟前`;
  if (diffHours < 24) return `${diffHours}小时前`;
  return `${diffDays}天前`;
};

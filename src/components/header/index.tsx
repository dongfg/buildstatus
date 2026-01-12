import { Activity, RefreshCw } from "lucide-react";

export default function Header() {
  return (
    <header className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-8">
      <div className="flex items-center gap-3 mb-2">
        <div className="p-2 rounded-lg bg-primary/10">
          <Activity className="w-6 h-6 text-primary" />
        </div>
        <h1 className="text-2xl font-bold text-foreground">CI/CD Dashboard</h1>
      </div>

      <button type="button" className="btn">
        <RefreshCw className="w-4 h-4 animate-spin" />
        刷新
      </button>
    </header>
  );
}

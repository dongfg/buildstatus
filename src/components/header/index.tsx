import { Activity } from "lucide-react";
import Refresh from "./Refresh";

export default function Header() {
  return (
    <header className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-8">
      <div className="flex items-center gap-3 mb-2">
        <div className="p-2 rounded-lg bg-primary/10">
          <Activity className="w-6 h-6 text-primary" />
        </div>
        <h1 className="text-2xl font-bold text-foreground">CI/CD Dashboard</h1>
      </div>

      <Refresh />
    </header>
  );
}

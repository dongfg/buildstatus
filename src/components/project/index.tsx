import { GitBranch, TrendingUp } from "lucide-react";
import type { BuildStatus } from "@/types/build";
import { BuildHistory } from "./BuildHistory";
import PlatformIcon from "./PlatformIcon";
import StatusBadge, { StatuLink } from "./StatusBadge";

type ProjectProps = {
  status: BuildStatus;
};

export default function Project({ status }: ProjectProps) {
  return (
    <figure className="p-5 w-full rounded-2xl bg-neutral">
      <div className="flex justify-between items-start">
        <div className="flex flex-col">
          <h3 className="font-semibold text-foreground truncate">Repo Name</h3>
          <p className="text-sm text-muted-foreground truncate font-mono">
            org/repo-name
          </p>
        </div>
        <StatusBadge status={status} />
      </div>
      <div className="flex justify-between pt-4">
        <PlatformIcon platform="cnb" />
        <StatuLink status={status} link="/todo" text="#31415" />
        <div className="flex items-center gap-1.5 text-sm text-muted-foreground ml-auto">
          <GitBranch className="w-3.5 h-3.5" />
          <span className="font-mono text-xs">master</span>
        </div>
      </div>
      <div className="divider m-0.5"></div>
      <div className="flex items-end justify-between gap-4">
        <div className="flex flex-col">
          <p className="text-xs text-muted-foreground mb-2">Build History</p>
          <BuildHistory />
        </div>
        <div className="flex flex-col items-end gap-1">
          <div className="flex items-center gap-1 text-xs text-muted-foreground">
            <TrendingUp className="w-3 h-3" />
            <span className="font-medium">88%</span>
          </div>
          <p className="text-xs text-muted-foreground">Avg 4m30s</p>
        </div>
      </div>
    </figure>
  );
}

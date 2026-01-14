import { Clock, GitBranch, Timer, TrendingUp } from "lucide-react";
import type { Project as IProject } from "@/types/build";
import { BuildHistory, formatDuration, formatTimeAgo } from "./BuildHistory";
import PlatformIcon from "./PlatformIcon";
import StatusBadge, { StatuLink } from "./StatusBadge";

type ProjectProps = {
  data: IProject;
};

export default function Project({ data }: ProjectProps) {
  const status = data.latestBuild.status;
  return (
    <figure className="p-5 w-full rounded-2xl bg-neutral relative">
      <StatusBadge status={status} />
      <div className="flex justify-between items-start">
        <div className="flex flex-col">
          <h3 className="font-semibold text-foreground truncate">
            {data.name}
          </h3>
          <p className="text-sm text-muted-foreground truncate font-mono">
            {data.id}
          </p>
        </div>
      </div>
      <div className="flex justify-between pt-4">
        <div className="flex justify-between items-center">
          <PlatformIcon platform={data.platform} />
          <div className="flex items-center gap-1.5 text-sm text-muted-foreground ml-2">
            <GitBranch className="w-3.5 h-3.5" />
            <span className="font-mono text-xs w-32 truncate">
              {data.latestBuild.branch}
            </span>
          </div>
        </div>
        <StatuLink
          status={status}
          link={data.latestBuild.link}
          text={data.latestBuild.id}
        />
      </div>

      <div className="flex items-center pt-4 gap-4 text-sm">
        <div className="flex items-center gap-1.5 text-muted-foreground">
          <Clock className="w-3.5 h-3.5" />
          <span>{formatTimeAgo(new Date(data.latestBuild.timestamp))}</span>
        </div>
        {data.latestBuild.duration > 0 && (
          <div className="flex items-center gap-1.5 text-muted-foreground">
            <Timer className="w-3.5 h-3.5" />
            <span>{formatDuration(data.latestBuild.duration)}</span>
          </div>
        )}
      </div>

      <div className="divider m-0.5"></div>
      <div className="flex items-end justify-between gap-4">
        <div className="flex flex-col">
          <p className="text-xs text-muted-foreground mb-2">Build History</p>
          <BuildHistory builds={data.recentBuilds} />
        </div>
        <div className="flex flex-col items-end gap-1">
          <div className="flex items-center gap-1 text-xs text-muted-foreground">
            <TrendingUp className="w-3 h-3" />
            <span className="font-medium">{data.successRate}%</span>
          </div>
          <p className="text-xs text-muted-foreground">
            Avg {formatDuration(data.avgDuration)}
          </p>
        </div>
      </div>
    </figure>
  );
}

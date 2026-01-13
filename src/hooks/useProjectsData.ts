import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import type { Project as IProject, ProjectStats } from "@/types/build";

const getProjects = async (platform?: string): Promise<IProject[]> => {
  const res = await fetch(
    platform ? `/api/projects?platform=${platform}` : `/api/projects`,
  );
  return await res.json();
};

const calcStats = (projects: IProject[]): ProjectStats => {
  const stats = {
    success: 0,
    failure: 0,
    running: 0,
    pending: 0,
    successRate: 0,
  };
  const builds = projects.flatMap((p) => p.recentBuilds || []);
  builds.forEach((build) => {
    const status = build.status;
    if (Object.hasOwn(stats, status)) {
      stats[status]++;
    }
  });
  const total = builds.length;
  const successRate =
    total === 0 ? 0 : Math.floor((stats.success / total) * 100);
  stats.successRate = successRate;
  return stats;
};

export const useProjectsData = (platform?: string) => {
  const { data: projects, isFetching } = useQuery({
    queryKey: ["projects", platform],
    queryFn: async () => {
      const data = await getProjects(platform);
      return data;
    },
  });

  const stats = useMemo(() => {
    return calcStats(projects || []);
  }, [projects]);

  return {
    projects,
    isFetching,
    stats,
  };
};

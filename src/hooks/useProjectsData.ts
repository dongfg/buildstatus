import { useQuery } from "@tanstack/react-query";
import { useMemo, useRef } from "react";
import type {
  Project as IProject,
  ProjectList,
  ProjectStats,
} from "@/types/build";

const getProjects = async (
  platform?: string,
  refresh?: boolean,
): Promise<ProjectList> => {
  const params = { platform, refresh };
  const cleanParams = Object.fromEntries(
    Object.entries(params).filter(([_, v]) => v !== "" && v != null && v !== undefined),
  );
  const res = await fetch(
    `/api/projects?${new URLSearchParams(cleanParams as Record<string, string>)}`,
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
  const isRefreshed = useRef(false);
  const { data, isFetching, refetch } = useQuery({
    queryKey: ["projects", platform],
    queryFn: async () => {
      const data = await getProjects(platform, isRefreshed.current);
      isRefreshed.current = false;
      return data;
    },
    refetchOnWindowFocus: false,
  });

  const stats = useMemo(() => {
    return calcStats(data?.projects || []);
  }, [data?.projects]);

  const manualRefresh = async () => {
    isRefreshed.current = true;
    await refetch();
  };

  return {
    projects: data?.projects,
    lastModified: data?.lastModified,
    isFetching,
    stats,
    manualRefresh,
  };
};

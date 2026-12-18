import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo } from "react";
import type {
  Project as IProject,
  ProjectList,
  ProjectStats,
} from "@/types/build";
import type { RefreshJob } from "@/types/refresh";

const getProjects = async (platform?: string): Promise<ProjectList> => {
  const params = new URLSearchParams();
  if (platform) {
    params.set("platform", platform);
  }
  const query = params.toString();
  const res = await fetch(query ? `/api/projects?${query}` : "/api/projects");
  if (!res.ok) {
    throw new Error(`请求失败 (${res.status})`);
  }
  return await res.json();
};

const refreshProjects = async (jobId: string): Promise<ProjectList> => {
  const res = await fetch(`/api/refresh?jobId=${encodeURIComponent(jobId)}`, {
    method: "POST",
  });
  if (!res.ok) {
    if (res.status === 401) {
      throw new Error("请先登录");
    }
    if (res.status === 429) {
      throw new Error("刷新过于频繁，请稍后重试");
    }
    throw new Error(`刷新失败 (${res.status})`);
  }
  return await res.json();
};

export const getRefreshProgress = async (
  jobId: string,
): Promise<RefreshJob> => {
  const res = await fetch(`/api/refresh?jobId=${encodeURIComponent(jobId)}`, {
    method: "GET",
    cache: "no-store",
  });
  if (!res.ok) {
    throw new Error(`获取刷新进度失败 (${res.status})`);
  }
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
  const queryClient = useQueryClient();
  const queryKey = useMemo(() => ["projects", platform] as const, [platform]);
  const { data, isFetching } = useQuery({
    queryKey,
    queryFn: () => getProjects(platform),
    refetchOnWindowFocus: false,
  });

  const stats = useMemo(() => {
    return calcStats(data?.projects || []);
  }, [data?.projects]);

  const manualRefresh = async (jobId: string) => {
    const refreshed = await refreshProjects(jobId);
    queryClient.setQueryData(["projects", undefined], refreshed);
    await queryClient.invalidateQueries({
      queryKey: ["projects"],
      refetchType: "active",
    });
  };

  return {
    projects: data?.projects,
    lastModified: data?.lastModified,
    isFetching,
    stats,
    manualRefresh,
  };
};

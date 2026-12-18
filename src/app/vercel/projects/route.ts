import { Vercel } from "@vercel/sdk";
import type { Build, BuildStatus, Project } from "@/types/build";

const vercel = new Vercel({
  bearerToken: process.env.VERCEL_TOKEN,
});

function mappingBuildStatus(originalState?: string | null): BuildStatus {
  switch (originalState ?? "QUEUED") {
    case "BUILDING":
    case "INITIALIZING":
      return "running";
    case "QUEUED":
      return "pending";
    case "READY":
      return "success";
    case "ERROR":
    case "CANCELED":
    case "DELETED":
      return "failure";
    default:
      return "failure";
  }
}

function getErrorMessage(error: unknown): string {
  if (error instanceof Error && error.message) {
    return error.message;
  }
  return typeof error === "string" ? error : "未知错误";
}

function getErrorStatus(error: unknown): number {
  if (typeof error === "object" && error !== null) {
    const record = error as Record<string, unknown>;
    for (const key of ["statusCode", "status"]) {
      const value = record[key];
      if (typeof value === "number" && value >= 400 && value < 600) {
        return value;
      }
    }
  }
  return 500;
}

export async function GET() {
  try {
    const authUser = await vercel.user.getAuthUser();
    const user = authUser?.user;
    if (!user) {
      return Response.json({ error: "Vercel 未返回用户信息" }, { status: 502 });
    }

    const defaultTeamId = user.defaultTeamId;
    let teamId =
      defaultTeamId ||
      process.env.VERCEL_TEAM_ID ||
      process.env.VERCEL_ORG_ID ||
      "";
    let teamSlug = user.username;

    if (teamId) {
      try {
        const team = await vercel.teams.getTeam({ teamId });
        teamSlug = team.slug || teamSlug;
      } catch (error) {
        if (defaultTeamId) {
          throw error;
        }
        console.warn(
          `[vercel] getTeam 失败，按个人账号继续: ${getErrorMessage(error)}`,
        );
        teamId = "";
      }
    }

    const result = await vercel.projects.getProjects({
      ...(teamId ? { teamId } : {}),
      limit: "100",
    });
    const projectList = Array.isArray(result) ? result : result.projects;

    const since = Date.now() - 30 * 24 * 60 * 60 * 1000;
    const projects: Project[] = [];
    for (const p of projectList ?? []) {
      const deployments = await vercel.deployments.getDeployments({
        projectId: p.id,
        limit: 10,
        since,
        ...(teamId ? { teamId } : {}),
      });
      const builds: Build[] = deployments.deployments.map((d) => {
        const createdAt = d.createdAt ?? 0;
        return {
          id: d.uid,
          link: d.inspectorUrl ?? "",
          platform: "Vercel",
          repository: d.name ?? p.name,
          branch: d.source ?? "",
          status: mappingBuildStatus(d.state),
          timestamp: new Date(createdAt),
          duration: Math.max(0, (d.ready ?? createdAt) - createdAt),
        };
      });
      if (builds.length === 0) {
        continue;
      }
      projects.push({
        id: `${teamSlug}/${p.name}`,
        link: `https://vercel.com/${teamSlug}/${p.name}`,
        name: p.name,
        platform: "Vercel",
        repository: p.name,
        avgDuration: 0,
        successRate: 0,
        latestBuild: builds[0],
        recentBuilds: builds,
      });
    }

    return Response.json(projects);
  } catch (error) {
    console.error("[vercel] 获取项目失败:", error);
    return Response.json(
      { error: getErrorMessage(error) },
      { status: getErrorStatus(error) },
    );
  }
}

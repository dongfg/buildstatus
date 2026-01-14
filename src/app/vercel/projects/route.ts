import { Build, BuildStatus, Project } from "@/types/build";
import { Vercel } from "@vercel/sdk";
import { GetDeploymentsState } from "@vercel/sdk/models/getdeploymentsop.js";
import type { GetProjectsResponseBody3 } from "@vercel/sdk/models/getprojectsop.js";

const vercel = new Vercel({
  bearerToken: process.env.VERCEL_TOKEN,
});

function mappingBuildStatus(
  originalState: GetDeploymentsState
): BuildStatus {
  switch (originalState) {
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

export async function GET() {
  const user = await vercel.user.getAuthUser();
  const team = await vercel.teams.getTeam({
    teamId: user?.user.defaultTeamId || "",
  });
  const result = await vercel.projects.getProjects({
  }) as GetProjectsResponseBody3;

  const projects = [];
  for (const p of result.projects) {
    const now = new Date();
    const deployments = await vercel.deployments.getDeployments({
      projectId: p.id,
      limit: 10,
      since: new Date(now.setMonth(now.getMonth() - 1)).getTime()
    });
    const builds = deployments.deployments.map(d => {
      return {
        id: d.uid,
        link: d.inspectorUrl,
        platform: "Vercel",
        repository: d.name,
        branch: d.source,
        status: mappingBuildStatus(d.state || "QUEUED"),
        timestamp: new Date(d.createdAt || 0),
        duration: (d.ready || 0) - (d.createdAt || 0)
      } as Build;
    });
    if (builds.length === 0) {
      continue;
    }
    projects.push({
      id: `${team.slug}/${p.name}`,
      link: `https://vercel.com/${team.slug}/${p.name}`,
      name: p.name,
      platform: "Vercel",
      repository: p.name,
      avgDuration: 0,
      successRate: 0,
      latestBuild: builds[0],
      recentBuilds: builds,
    } as Project);
  }

  return Response.json(projects)
}
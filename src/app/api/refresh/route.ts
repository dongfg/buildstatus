import { type NextRequest, NextResponse } from "next/server";
import { auth0 } from "@/lib/auth0";

const JOB_ID_PATTERN = /^[A-Za-z0-9_-]{1,64}$/;

async function forwardRefreshRequest(request: NextRequest, init: RequestInit) {
  const session = await auth0.getSession();
  if (!session) {
    return NextResponse.json({ error: "unauthorized" }, { status: 401 });
  }

  const token = process.env.REFRESH_API_TOKEN;
  if (!token) {
    console.error("缺少 REFRESH_API_TOKEN 环境变量");
    return NextResponse.json(
      { error: "server misconfigured" },
      { status: 500 },
    );
  }

  const jobId = request.nextUrl.searchParams.get("jobId");
  if (jobId && !JOB_ID_PATTERN.test(jobId)) {
    return NextResponse.json({ error: "invalid jobId" }, { status: 400 });
  }

  const baseUrl = process.env.APP_BASE_URL || request.nextUrl.origin;
  const target = new URL("/api/projects", baseUrl);
  if (jobId) {
    target.searchParams.set("jobId", jobId);
  }

  try {
    const upstream = await fetch(target, {
      ...init,
      headers: {
        ...init.headers,
        "X-Refresh-Token": token,
      },
      cache: "no-store",
    });
    const body = await upstream.text();
    const responseHeaders: Record<string, string> = {
      "Content-Type":
        upstream.headers.get("content-type") ??
        "application/json; charset=utf-8",
      "Cache-Control": "no-store",
    };
    const jobHeader = upstream.headers.get("x-refresh-job-id");
    if (jobHeader) {
      responseHeaders["X-Refresh-Job-Id"] = jobHeader;
    }
    return new NextResponse(body, {
      status: upstream.status,
      headers: responseHeaders,
    });
  } catch (err) {
    console.error("刷新请求失败", err);
    return NextResponse.json({ error: "refresh failed" }, { status: 502 });
  }
}

export async function POST(request: NextRequest) {
  return forwardRefreshRequest(request, { method: "POST" });
}

export async function GET(request: NextRequest) {
  const jobId = request.nextUrl.searchParams.get("jobId");
  if (!jobId || !JOB_ID_PATTERN.test(jobId)) {
    return NextResponse.json({ error: "invalid jobId" }, { status: 400 });
  }
  const baseUrl = process.env.APP_BASE_URL || request.nextUrl.origin;
  const target = new URL("/api/projects", baseUrl);
  target.searchParams.set("progress", "true");
  target.searchParams.set("jobId", jobId);

  const session = await auth0.getSession();
  if (!session) {
    return NextResponse.json({ error: "unauthorized" }, { status: 401 });
  }
  const token = process.env.REFRESH_API_TOKEN;
  if (!token) {
    console.error("缺少 REFRESH_API_TOKEN 环境变量");
    return NextResponse.json(
      { error: "server misconfigured" },
      { status: 500 },
    );
  }

  try {
    const upstream = await fetch(target, {
      method: "GET",
      headers: {
        "X-Refresh-Token": token,
      },
      cache: "no-store",
    });
    const body = await upstream.text();
    return new NextResponse(body, {
      status: upstream.status,
      headers: {
        "Content-Type":
          upstream.headers.get("content-type") ??
          "application/json; charset=utf-8",
        "Cache-Control": "no-store",
      },
    });
  } catch (err) {
    console.error("获取刷新进度失败", err);
    return NextResponse.json({ error: "progress failed" }, { status: 502 });
  }
}

import { type NextRequest, NextResponse } from "next/server";
import { auth0 } from "@/lib/auth0";

export async function POST(request: NextRequest) {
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

  const baseUrl = process.env.APP_BASE_URL || request.nextUrl.origin;
  try {
    const upstream = await fetch(new URL("/api/projects", baseUrl), {
      method: "POST",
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
    console.error("刷新请求失败", err);
    return NextResponse.json({ error: "refresh failed" }, { status: 502 });
  }
}

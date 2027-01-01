import { NextRequest, NextResponse } from "next/server";

type Context = { params: Promise<{ path: string[] }> };
const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

function allowed(method: string, parts: string[]) {
  if (parts.length === 1 && parts[0] === "applications")
    return method === "GET" || method === "POST";
  if (parts[0] === "applications" && uuid.test(parts[1] ?? "")) {
    if (parts.length === 2) return method === "GET" || method === "PATCH";
    if (
      parts.length === 3 &&
      ["telemetry", "anomalies", "alerts", "predictions", "models"].includes(
        parts[2],
      )
    )
      return method === "GET";
  }
  return (
    parts.length === 2 &&
    parts[0] === "alerts" &&
    /^\d+$/.test(parts[1]) &&
    method === "PATCH"
  );
}

async function forward(req: NextRequest, context: Context) {
  const { path } = await context.params;
  if (!allowed(req.method, path))
    return NextResponse.json(
      { error: "Endpoint not available" },
      { status: 404 },
    );
  const auth = req.headers.get("authorization");
  if (!auth)
    return NextResponse.json(
      { error: "Bearer token required" },
      { status: 401 },
    );
  const upstream = (
    process.env.SENTINEL_API_URL ?? "http://localhost:8080"
  ).replace(/\/$/, "");
  const url = new URL(
    upstream + "/api/v1/" + path.map(encodeURIComponent).join("/"),
  );
  const limit = req.nextUrl.searchParams.get("limit");
  if (limit !== null) url.searchParams.set("limit", limit);
  try {
    const text = req.method === "GET" ? undefined : await req.text();
    if (text && text.length > 16_384)
      return NextResponse.json({ error: "Request too large" }, { status: 413 });
    const res = await fetch(url, {
      method: req.method,
      cache: "no-store",
      headers: { Authorization: auth, "Content-Type": "application/json" },
      body: text,
      signal: AbortSignal.timeout(15000),
    });
    return new NextResponse(await res.text(), {
      status: res.status,
      headers: {
        "Content-Type": "application/json",
        "Cache-Control": "no-store",
      },
    });
  } catch {
    return NextResponse.json(
      { error: "Sentinel API is unavailable" },
      { status: 502 },
    );
  }
}
export const GET = forward;
export const POST = forward;
export const PATCH = forward;

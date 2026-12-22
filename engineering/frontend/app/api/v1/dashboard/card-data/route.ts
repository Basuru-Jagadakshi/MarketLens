import { NextRequest, NextResponse } from "next/server";

const BACKEND_API = `${process.env.BACKEND_API_URL}/api/v1`;

// GET /api/v1/dashboard/card-data?job-market=local|foreign|all
// Returns all-time headline numbers: source count, total vacancy count, industry count.
export async function GET(request: NextRequest) {
  const jobMarket = new URL(request.url).searchParams.get("job-market");
  const query = jobMarket ? `?${new URLSearchParams({ "job-market": jobMarket })}` : "";
  const res = await fetch(`${BACKEND_API}/dashboard-card-data${query}`, { cache: "no-store" });
  if (!res.ok) {
    const error = await res.json().catch(() => ({ error: "Failed to fetch dashboard card data" }));
    return NextResponse.json(error, { status: res.status });
  }
  const data = await res.json();
  return NextResponse.json(data);
}


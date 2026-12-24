import { useQuery } from "@tanstack/react-query";
import { ENV } from "@/config/env";
import {
  DashboardOverview,
  DashboardCardData,
} from "@/types/dashboard";
import { isValidDateRange } from "@/lib/date-range";
import { fetchJson } from "@/lib/fetch-json";
import { DEFAULT_JOB_MARKET, JOB_MARKET_PARAM, type JobMarket } from "@/lib/job-market";

const BASE = ENV.NEXT_PUBLIC_API_BASE_URL;

async function fetchDashboardOverview(fromDate: string, toDate: string, jobMarket: JobMarket, signal?: AbortSignal): Promise<DashboardOverview> {
  const params = new URLSearchParams({ "from-date": fromDate, "to-date": toDate, [JOB_MARKET_PARAM]: jobMarket });
  return fetchJson<DashboardOverview>(`${BASE}/dashboard/overview?${params.toString()}`, { signal, errorMessage: "Failed to fetch dashboard overview" });
}

async function fetchDashboardCardData(jobMarket: JobMarket, signal?: AbortSignal): Promise<DashboardCardData> {
  const params = new URLSearchParams({ [JOB_MARKET_PARAM]: jobMarket });
  return fetchJson<DashboardCardData>(`${BASE}/dashboard/card-data?${params.toString()}`, { signal, errorMessage: "Failed to fetch dashboard card data" });
}

export function useDashboardCardData(jobMarket: JobMarket = DEFAULT_JOB_MARKET) {
  return useQuery<DashboardCardData>({
    queryKey: ["dashboard", "card-data", jobMarket],
    queryFn: ({ signal }) => fetchDashboardCardData(jobMarket, signal),
    staleTime: Infinity,
  });
}

export function useDashboardOverview(fromDate: string, toDate: string, jobMarket: JobMarket = DEFAULT_JOB_MARKET) {
  return useQuery<DashboardOverview>({
    queryKey: ["dashboard", "overview", fromDate, toDate, jobMarket],
    queryFn: ({ signal }) => fetchDashboardOverview(fromDate, toDate, jobMarket, signal),
    enabled: isValidDateRange(fromDate, toDate),
  });
}
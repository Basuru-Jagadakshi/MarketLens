/**
 * The job markets the analytics endpoints can count. The backend counts both
 * together unless it is told which one, so every analytics request names one.
 */
export const JOB_MARKETS = ["local", "foreign"] as const;

export type JobMarket = (typeof JOB_MARKETS)[number];

/** The dashboard shows Sri Lankan jobs unless a market is chosen. */
export const DEFAULT_JOB_MARKET: JobMarket = "local";

/** The query parameter that carries the job market, on the BFF routes and the backend alike. */
export const JOB_MARKET_PARAM = "job-market";

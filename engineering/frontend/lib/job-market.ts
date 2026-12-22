/**
 * The dashboard shows Sri Lankan jobs only. The backend counts local and
 * foreign jobs together unless it is told which market to count, so every
 * analytics request asks for this one.
 */
export const JOB_MARKET = "local";

/** The query parameter that carries the job market, on the BFF routes and the backend alike. */
export const JOB_MARKET_PARAM = "job-market";

import { cacheLife, cacheTag } from "next/cache";

import { ICY_JOSEPH } from "lib/github/constants";

export type ContributionCalendar = {
  /** First day shown, always a Sunday (YYYY-MM-DD). */
  start: string;
  /** Day the calendar was fetched (YYYY-MM-DD). */
  asOf: string;
  /** Total contributions in the window, as shown on the profile. */
  total: number;
  /** One entry per week, Sunday first. Levels 0-4, -1 for days outside the window. */
  weeks: number[][];
};

const DAY = /data-date="(\d{4}-\d{2}-\d{2})" id="contribution-day-component-(\d)-(\d+)" data-level="(\d)"/g;
const TOTAL = /([\d,]+)\s+contributions?\s+in the last year/;

/**
 * The rolling 12-month contribution calendar from the public profile.
 * Read from the profile HTML because the GraphQL calendar misses org work
 * behind SSO, which is most of the activity since 2025.
 */
export async function getContributionCalendar(): Promise<ContributionCalendar | null> {
  "use cache";
  cacheTag("github");

  const calendar = await readCalendar();
  // Cache a failure briefly, so /live/data recovers soon after.
  if (calendar === null) cacheLife("minutes");
  else cacheLife("hours");
  return calendar;
}

async function readCalendar(): Promise<ContributionCalendar | null> {
  let html: string;
  try {
    const res = await fetch(`https://github.com/users/${ICY_JOSEPH}/contributions`);
    if (!res.ok) return null;
    html = await res.text();
  } catch {
    return null;
  }

  const weeks: number[][] = [];
  let start = "";
  for (const [, date, day, week, level] of html.matchAll(DAY)) {
    const w = Number(week);
    const d = Number(day);
    while (weeks.length <= w) weeks.push(Array(7).fill(-1));
    weeks[w][d] = Number(level);
    if (w === 0 && d === 0) start = date;
  }

  const total = Number(html.replace(/\s+/g, " ").match(TOTAL)?.[1].replace(/,/g, ""));
  if (!start || weeks.length === 0 || !Number.isFinite(total)) return null;

  return { start, asOf: new Date().toISOString().slice(0, 10), total, weeks };
}

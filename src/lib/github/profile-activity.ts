import { cacheLife, cacheTag } from "next/cache";

import { ICY_JOSEPH } from "lib/github/constants";

/**
 * Yearly activity total as shown on the public GitHub profile calendar.
 *
 * The GraphQL calendar undercounts org work behind SSO, while the public
 * profile counts it (anonymized). There is no API for that number, so we read
 * the calendar fragment GitHub serves to the profile page. Returns null if the
 * request fails or the markup changes, so callers can fall back to commits.
 */
export async function getProfileActivity(
  year: number,
  isCurrentYear: boolean,
): Promise<number | null> {
  "use cache";
  cacheTag("github");

  const total = await readProfileActivity(year);
  // Cache a failure briefly, so one bad request at build time doesn't stick.
  if (total === null) cacheLife("minutes");
  else if (isCurrentYear) cacheLife("days");
  else cacheLife("max");
  return total;
}

async function readProfileActivity(year: number): Promise<number | null> {
  try {
    const res = await fetch(
      `https://github.com/users/${ICY_JOSEPH}/contributions?from=${year}-01-01&to=${year}-12-31`,
      { headers: { accept: "text/html" } },
    );
    if (!res.ok) return null;

    const html = (await res.text()).replace(/\s+/g, " ");
    const match = html.match(
      new RegExp(`([\\d,]+) contributions? in ${year}`),
    );
    if (!match) return null;

    const total = Number(match[1].replaceAll(",", ""));
    return Number.isFinite(total) ? total : null;
  } catch {
    return null;
  }
}

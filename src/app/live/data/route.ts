import { getContributionCalendar } from "lib/github/calendar";

/** Calendar data for the Go route at /live, which can't cache on its own. */
export async function GET() {
  const calendar = await getContributionCalendar();
  if (!calendar) {
    return Response.json({ error: "calendar unavailable" }, { status: 503 });
  }
  return Response.json(calendar);
}

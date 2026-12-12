/**
 * Absolute site origin for metadata / OG.
 * Uses Vercel system envs, no `NEXT_PUBLIC_*`. Production uses the production
 * domain, since `VERCEL_URL` is the per-deployment host, which may sit behind
 * Deployment Protection. Previews use their own deployment host.
 */
export function siteOrigin(): string {
  const host =
    (process.env.VERCEL_ENV === "production"
      ? process.env.VERCEL_PROJECT_PRODUCTION_URL
      : undefined) ??
    process.env.VERCEL_URL ??
    "localhost:3000";
  const protocol =
    host.startsWith("localhost") || host.startsWith("127.") ? "http" : "https";
  return `${protocol}://${host}`;
}

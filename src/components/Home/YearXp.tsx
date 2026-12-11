import Link from "next/link";

import { formatCount } from "lib/format";
import type { YearContributionTotal } from "lib/github/year-totals";

type YearXpProps = {
  years: YearContributionTotal[];
  careerTotal: number;
  careerActivity: number | null;
  currentYear: number;
};

export function YearXp({
  years,
  careerTotal,
  careerActivity,
  currentYear,
}: YearXpProps) {
  if (years.length === 0) return null;

  // Bars follow activity when every year has it, otherwise commits.
  const hasActivity = careerActivity !== null;
  const barValue = (entry: YearContributionTotal) =>
    hasActivity ? (entry.activity ?? 0) : entry.total;
  const peak = Math.max(...years.map(barValue), 1);

  return (
    <div className="home-xp" aria-label="Contributions by year">
      <p className="home-xp__career">
        {hasActivity ? (
          <>
            <span className="home-human__stat">
              {formatCount(careerActivity)}
            </span>{" "}
            contributions ·{" "}
          </>
        ) : null}
        <span className="home-human__stat">{formatCount(careerTotal)}</span>{" "}
        commits
      </p>
      <p className="home-xp__rubric">
        Commits and total activity per year, from GitHub. Activity counts
        commits, pull requests, reviews, issues and discussions, including
        private work. {currentYear} is year-to-date. Tap a year to see the
        work.
      </p>

      <ol className="home-xp__list">
        {years.map((entry) => {
          const value = barValue(entry);
          const fill = Math.max(4, Math.round((value / peak) * 100));
          const isCurrent = entry.year === currentYear;
          return (
            <li key={entry.year} className="home-xp__row">
              <Link
                href={`/contributions/${entry.year}`}
                className="home-xp__link"
                title={`Explore ${entry.year} · public ${entry.public} · private ${entry.private}`}
              >
                <span className="home-xp__year">
                  {entry.year}
                  {isCurrent ? (
                    <span className="home-xp__ytd" title="Year to date">
                      {" "}
                      ytd
                    </span>
                  ) : null}
                </span>
                <div
                  className="home-xp__bar"
                  role="meter"
                  aria-valuenow={value}
                  aria-valuemin={0}
                  aria-valuemax={peak}
                  aria-label={`${entry.year}: ${hasActivity ? `${value} contributions, ` : ""}${entry.total} commits${isCurrent ? " year to date" : ""}`}
                >
                  <span
                    className="home-xp__fill"
                    style={{ width: `${fill}%` }}
                  />
                </div>
                <span className="home-xp__total">{formatCount(value)}</span>
                {hasActivity ? (
                  <span className="home-xp__commits">
                    {formatCount(entry.total)} commits
                  </span>
                ) : null}
              </Link>
            </li>
          );
        })}
      </ol>
    </div>
  );
}

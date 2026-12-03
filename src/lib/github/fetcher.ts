import { cacheLife, cacheTag } from "next/cache";

import { yearRange } from "helpers";
import {
  GET_ORG_AVATAR_URL,
  GET_USER,
  GET_YEAR_CONTRIBUTIONS,
} from "lib/github/queries";

import { ICY_JOSEPH } from "./constants";

const redactedGitHubRepositoryData = (
  data: IcyJoseph.GitHub["contributionsCollection"]["commitContributionsByRepository"],
) => {
  return data
    .filter(({ repository }) => {
      const ownedByViewer = repository.owner.login === ICY_JOSEPH;

      const active = !repository.isArchived && !repository.isDisabled;

      if (ownedByViewer) return active;

      const isPublic = !repository.isPrivate;

      return isPublic;
    })
    .map((entry) => {
      const hideUrl =
        entry.repository.isPrivate ||
        entry.repository.isArchived ||
        entry.repository.isDisabled;

      const ownedByViewer = entry.repository.owner.login === ICY_JOSEPH;

      return {
        ...entry,
        repository: {
          ...entry.repository,
          url: hideUrl ? "" : entry.repository.url,
          homepageUrl: ownedByViewer ? entry.repository.homepageUrl : "",
        },
      };
    });
};

type GitHubProfile = Omit<
  IcyJoseph.GitHub,
  "repositoryDiscussionComments" | "repositories"
> & {
  repositoryDiscussionComments: {
    totalCount: number;
  };
};

type GitHubLanguages = Array<IcyJoseph.LanguageEdge>;

const githubAuth = {
  baseURL: "https://api.github.com",
  headers: {
    Authorization: `Bearer ${process.env.GITHUB_TOKEN}`,
    "Content-Type": "application/json",
  },
};

const GRAPHQL_ATTEMPTS = 3;

/**
 * GitHub GraphQL occasionally answers with an HTML 5xx page (heavy
 * contribution queries, many in parallel at build time). Retry those, and
 * fail with the status instead of a JSON.parse error.
 */
export const queryGitHub = async <Response>(
  query: string,
  variables: Record<string, string>,
): Promise<{ data: Response }> => {
  let lastError = "";

  for (let attempt = 1; attempt <= GRAPHQL_ATTEMPTS; attempt++) {
    const res = await fetch(`${githubAuth.baseURL}/graphql`, {
      method: "POST",
      headers: githubAuth.headers,
      body: JSON.stringify({ query, variables }),
    });

    const isJson = res.headers.get("content-type")?.includes("json");
    if (res.ok && isJson) return res.json();

    lastError = `GitHub GraphQL ${res.status} ${res.statusText}`;
    // 4xx other than rate limits won't get better on retry.
    if (res.status < 500 && res.status !== 403 && res.status !== 429) break;
    if (attempt < GRAPHQL_ATTEMPTS) {
      await new Promise((resolve) => setTimeout(resolve, 1000 * attempt));
    }
  }

  throw new Error(`${lastError} (variables: ${JSON.stringify(variables)})`);
};

export const gitHubProfile = async (): Promise<{
  profile: GitHubProfile;
  languages: GitHubLanguages;
  companyAvatarUrl: string;
}> => {
  "use cache";
  cacheLife("days");
  cacheTag("github");

  const response = await queryGitHub<{ user: IcyJoseph.GitHub }>(GET_USER, {
    login: ICY_JOSEPH,
    // `new Date()` is allowed inside `"use cache"` (this function).
    ...yearRange(new Date().getFullYear()),
  });
  const githubData = response.data.user;

  const { repositories, ...otherData } = githubData;

  const orgAvatarUrlPromise = githubData.company
    ? queryGitHub<{
        organization: { avatarUrl: string | null };
      }>(GET_ORG_AVATAR_URL, { login: githubData.company.replace("@", "") })
    : Promise.resolve({ data: { organization: { avatarUrl: null } } });

  const profile: GitHubProfile = {
    ...otherData,
    contributionsCollection: {
      ...githubData.contributionsCollection,
      commitContributionsByRepository: redactedGitHubRepositoryData(
        githubData.contributionsCollection.commitContributionsByRepository,
      ),
    },
    repositoryDiscussionComments: {
      totalCount: githubData.repositoryDiscussionComments.totalCount,
    },
  };

  const languagesAggregate: Map<string, IcyJoseph.LanguageEdge> = new Map();

  repositories.nodes.forEach((curr) => {
    if (curr.isArchived) return;

    curr.languages.edges.forEach((lang) => {
      if (!lang) return;

      const current = languagesAggregate.get(lang.node.name) || lang;

      if (current !== lang) {
        current.size += lang.size;
      }

      languagesAggregate.set(lang.node.name, current);
    });
  });

  const topLanguages = Array.from(languagesAggregate.entries())
    .sort((lhs, rhs) => rhs[1].size - lhs[1].size)
    .map(([_, value]) => value)
    .slice(0, 4);

  const languages = topLanguages;

  const orgAvatarUrlData = await orgAvatarUrlPromise;
  const companyAvatarUrl =
    orgAvatarUrlData?.data?.organization?.avatarUrl ?? "";

  return {
    profile,
    languages,
    companyAvatarUrl,
  };
};

type ContributionData = IcyJoseph.GitHub["contributionsCollection"];

export const gitHubContributions = async (
  year: number,
): Promise<ContributionData> => {
  const variables = { ...yearRange(year), login: ICY_JOSEPH };

  const { data } = await queryGitHub<{
    user: Pick<IcyJoseph.GitHub, "contributionsCollection">;
  }>(GET_YEAR_CONTRIBUTIONS, variables);

  const githubData = {
    ...data.user.contributionsCollection,
    commitContributionsByRepository: redactedGitHubRepositoryData(
      data.user.contributionsCollection.commitContributionsByRepository,
    ),
  };

  return githubData;
};

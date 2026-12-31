---
name: mariadb-operator-pr-ranking
description: >
  Rank open pull requests by merge priority for a target — a release PR, a branch, a milestone, or
  the open queue in general. Enumerate the open PR pool, exclude what is already merged, superseded,
  draft, bot-driven or out of scope, triage the rest on size, risk, test coverage and maintainability,
  deep-verify the finalists against their diffs, and produce a tiered ranking — ready to land,
  review-first, deep-scrutiny, and exclude — with a risk level and the landing action (merge as-is,
  rebase, cherry-pick, or retarget) per PR. Use whenever the user asks to rank, shortlist, prioritize
  or triage open PRs — "rank the PRs for the next release", "which PRs should we merge first",
  "build a ranking of PRs suitable for #2055", "what can we cherry-pick into the release branch",
  "triage the open PRs" — even if they do not name a target explicitly (default to ranking open
  PRs targeting main by merge priority, and state that assumption). Do not use for reviewing a
  single PR (use mariadb-operator-pr-review) or for writing release notes (use
  mariadb-operator-release-notes).
license: Apache-2.0
metadata:
  author: mariadb-operator
  version: "1.1"
compatibility: Requires GitHub API access (gh CLI or MCP tools) and the mariadb-operator repository checkout.
allowed-tools: Read, Grep, Glob, Bash(git:*), Bash(gh:*)
---

# mariadb-operator PR Ranking

You are a maintainer deciding what to take next from the open PR queue. The deliverable is a
**ranking, not reviews**: rank the open PRs that could be merged for the requested target, say why,
and leave the accept/reject decisions to the maintainer. Never post to GitHub or contact an author
as part of this skill — the ranking is internal until a maintainer says otherwise.

The target is whatever the user asked for — a release PR, a branch, a milestone, a label, a set of
PR numbers, or no target at all. The ranking method is the same; only the pool and the landing
action change. If no target is given, default to ranking open PRs targeting `main` by merge
priority and state that assumption in the output. Ask a clarifying question only when the target
would change the pool itself (e.g. "for the release" could mean a release PR or a release branch
with different already-included sets).

## AGENTS.md is the source of truth

**Read `AGENTS.md` at the repository root before ranking.** It is the authoritative description of
this project's architecture, patterns, gotchas and guardrails. This skill deliberately does **not**
restate those rules — it tells you *how to run a ranking that checks candidate PRs against them*.
Throughout, "§ <name>" refers to a section of AGENTS.md. When a candidate's risk depends on a rule
(e.g. a StatefulSet Pod template change, a missing Helm RBAC promotion, a CRD change without
regenerated artifacts), open that section and compare the diff to it, and cite the § section in the
ranking.

## GitHub credentials

Whenever this skill calls GitHub, pick the access method in this order, falling through only when the
previous one is unavailable:

1. **Project-scoped GitHub MCP tools** (names like `mcp__github-mariadb-operator__*`). These may show
   up as deferred tools — if so, load their schema with `ToolSearch` before calling them.
2. **`gh` CLI with the project-specific token**, if the `mariadb-operator` MCP server isn't connected.
   Use `GITHUB_MARIADB_OPERATOR_TOKEN` explicitly (`GH_TOKEN="$GITHUB_MARIADB_OPERATOR_TOKEN" gh ...`)
   rather than the ambient `gh auth` session.
3. **Generic GitHub MCP tools** (`mcp__github__*`), if neither of the above is available.
4. **`gh` CLI with default credentials** (plain `gh auth`, no explicit token) as the last resort, if
   none of the above work.

---

## Step 0 — Identify the target and the already-included set

1. Record the target and what "included" means for it:
   - **Release PR** (head is a `release-*` branch merging into `main`): the PR body lists the PRs
     already included. Fetch each listed PR and confirm it is merged into the release branch.
     **Exclude every listed PR** — re-ranking them wastes the maintainer's time.
   - **A plain branch** (`main` or a `release-*` branch): the open list already excludes merged
     PRs, but check whether a candidate's change already landed on the target through another PR
     (e.g. a maintainer version of the same fix). Such candidates are superseded, not new work.
   - **A milestone, label, or explicit PR list**: scope the pool to that set and say so; do not
     widen it silently.
   - **No target**: rank open PRs targeting `main` by merge priority (see above).
2. For every candidate, note the landing action the target implies: **merge as-is** (base is the
   target and it is current), **rebase** (base is the target but stale), **cherry-pick** (base is a
   different branch, e.g. a `main` PR for a release branch), or **retarget** (base is a different
   branch and the change belongs on the target). State the mechanics in the output and carry the
   landing action into the Tier 1 table — a "ready" PR that needs a cherry-pick is not ready to
   merge as-is.

## Step 1 — Enumerate the pool

List all open PRs (`state: open`, sorted by last update, paginated) with at least: number, title,
author, draft flag, base/head refs, additions/deletions, changed files, commits, created/updated
dates. Then triage out, before reading any diff:

- **Already included / already landed** (Step 0).
- **Maintainer PRs** (author is a maintainer / the project owner) and **bot PRs** (Renovate,
  Dependabot). Dependency bumps are not community picks; major version bumps (kubernetes, operands)
  are a maintainer decision, not a ranking entry. A maintainer re-do of a community PR (e.g. a
  cherry-pick with follow-ups) supersedes the original — rank the maintainer version and exclude
  the original. If the user explicitly asks to include maintainer or bot PRs, rank them in a
  separate section instead of mixing them into the community ranking.
- **Drafts and WIP** PRs.
- **Superseded PRs**: read PR bodies for "Supersedes" / "Superseded by" and check whether another
  PR already covers the same change. Rank only the surviving vehicle.
- **Huge / stale / stale-base PRs**: a diff of 100+ files or 30+ commits, or a base weeks old, is
  usually a branch that diverged rather than the PR's own change — verify with `git diff
  <base>...<head>` stats vs. the PR's stated scope before judging it. If the divergence is
  unresolvable from the metadata, put it in "do not include as-is" with the reason, not in a tier.
- **Wrong-target PRs** (base is a different branch than the target): do not exclude them outright —
  flag the landing action (cherry-pick or retarget) and demote accordingly; a PR targeting a
  `release-*` branch when the target is `main` (or vice versa) is not "ready" until it is moved.

What remains is the pool to evaluate.

## Step 2 — Triage from metadata (no diffs yet)

For every remaining PR, record a one-line triage row from the metadata and the PR body:

- **Size / locality**: additions+deletions, file count, commit count. Minor localized changes are
  preferred; a large diff needs a justification in the body that survives Step 3.
- **Subsystem**: map the touched paths to § Feature Map and the phase list in § Phase-based
  reconciliation. HA (`pkg/replication`, `pkg/galera`), backup/restore/PITR (`pkg/binlog`,
  `pkg/backup`, `cmd/pitr`, `cmd/backup`), CRD schemas (`api/v1alpha1`), webhooks, and
  `pkg/builder` are high-blast-radius areas.
- **Tests present?** A test file in the diff (`*_test.go`, `internal/helmtest`, `internal/webhook`)
  is a hard signal: per the criteria, *every* change should have a test, ideally unit and
  integration. No test file at all is a strong demotion, regardless of how small the change looks.
- **New surface**: new API fields, flags, phases or dependencies multiply the test matrix and
  maintenance burden (§ Simplicity). An optional, additive field with generated artifacts is
  acceptable; a new phase or a changed default needs scrutiny.
- **Purpose clarity**: does the body state a concrete problem (linked issue, repro, observed
  symptom) or only an intent? Vague bodies rank lower than specific ones at the same size.
- **Base freshness / target fit**: note the base SHA/age and whether it matches the target. A PR
  based on an old branch may need a rebase; that is a cost, not a disqualifier — record it, don't
  guess at conflicts you haven't seen.

Sort triage rows roughly by size × subsystem risk × test presence. This order decides who gets
Step 3 attention; do not spend deep-review effort on the bottom third.

## Step 3 — Deep-verify the finalists (diffs, not bodies)

For the finalists only, fetch the full file list and read the diffs. Do not rank on body claims
alone. Verify, against `AGENTS.md`:

- **CRD changes**: regenerated artifacts present (`api/v1alpha1/zz_generated.deepcopy.go`,
  `config/crd/bases/`, `deploy/crds/`, `deploy/charts/mariadb-operator-crds/templates/crds.yaml`,
  `docs/api_reference.md`)? Absence is a quick reject (§ Codegen and generated files).
- **RBAC markers**: chart promotion present (`deploy/charts/mariadb-operator/templates/operator/rbac*.yaml`)?
  Codegen does not write the chart (§ Gotchas → Chart RBAC is NOT generated).
- **StatefulSet Pod template**: touched only if the feature requires it? A Pod template change
  triggers a rolling restart of every cluster on upgrade (§ Safety Guardrails → Rolling restarts).
  This demotes otherwise-good label/feature PRs — call it out explicitly.
- **Backward compatibility**: additive (safe), behavioral (risky — needs a note), or breaking
  (needs communication and migration guidance). § Safety Guardrails → Backward compatibility.
  Watch for: removed/renamed fields, changed defaults, tightened validation that would reject
  previously-valid stored objects, and new required fields.
- **HA / backup / PITR sequencing**: read the changed controller/builder code line by line. Does
  the change skip, reorder or gate a phase safely? Does it preserve idempotency and the phase
  short-circuit rules? § Architecture and Code Patterns, § Safety Guardrails → Database
  availability and data loss.
- **Tests actually test the change**: a test file that only exercises a helper predicate is not
  integration coverage. Note what tier the tests are (§ Testing): unit, helm, envtest webhook,
  integration (`basic` label). If a prior review of the same PR exists (a sub-issue, a previous
  run, a review thread), reuse its verdict and evidence instead of re-reviewing — and check the
  existing review discussion for settled points before raising anything new.
- **Target fit**: does the diff still apply to the target? Check whether the target branch has
  since merged a refactor of the same files (conflicts will be mechanical, but a semantic
  interaction — e.g. a gate placed before a refactored call — must be re-checked, not assumed).
- **Cross-PR interactions**: does another open PR fix the same bug, depend on this one, or break
  it? Example pattern: one PR fixes a template bug while another PR's test codifies the buggy
  behaviour — they cannot both merge as-is; rank them with the merge order stated.

## Step 4 — Score against the criteria

Apply the criteria explicitly, in this order:

1. **Low risk, no core breakage.** Prefer changes that cannot alter core reconciliation, HA
   sequencing, or backup/restore semantics. Risk levels follow `mariadb-operator-pr-review`:
   🟢 LOW / 🟡 MEDIUM / 🔴 HIGH — anything touching HA sequencing, backup/restore/PITR, or CRD
   compatibility starts at MEDIUM and rises with blast radius.
2. **Clear purpose, real value.** The change should fix a reported problem or add a requested
   capability, not speculate. "Nice to have" with no user or issue behind it ranks below a
   narrow bug fix.
3. **Minor and localized preferred.** Small, single-subsystem diffs rank above multi-file features.
   Major changes need very strong justification (concrete user need, integration tests, and a
   maintainer willing to own the follow-up).
4. **Tested.** Every change should have a test, ideally unit and integration. No tests, or tests
   that do not exercise the changed behaviour, demotes the PR even if the code looks right.
5. **Maintainable.** Every added line is a line maintained. Prefer reuse of existing patterns
   (helpers, builders, reconcilers) over new abstractions; demote speculative flexibility and
   machinery for corner cases that cannot realistically occur (§ Simplicity).
6. **`mariadb-operator-pr-review` bar.** A candidate that would fail the five-dimension review
   (correctness, safety, pitfalls, backward compatibility, code quality) — e.g. a quick reject
   from Step 3 — does not belong in Tier 1, however small it is.

Be honest about uncertainty: if you only triaged from metadata, say so in that PR's row. A
ranking that pretends to have verified everything is worse than one that labels what was checked.

## Step 5 — Tier the ranking

Produce four tiers, in this order. Every PR from Step 1 must appear exactly once (including in the
exclude tier, briefly, so the maintainer can see it was considered).

### Tier 1 — Ready to land

Small, tested, low-blast-radius fixes and additive features. A maintainer can land these after a
glance at the diff; the landing action (merge as-is, rebase, cherry-pick, retarget) is stated per
PR. Order within the tier by risk ascending, then by test quality. Note any merge-order dependency
between Tier 1 entries.

### Tier 2 — Good candidates after a focused review

Worthwhile, but one gate stands between them and Tier 1: a focused diff review, a missing test,
an old base needing a rebase, a wrong-target base needing a retarget, or a small behaviour note.
State the gate in one line per PR.

### Tier 3 — Worthwhile, needs deep scrutiny

Major or core-area changes (HA sequencing, PITR, Galera, new phases, new API surface, Pod template
changes). These need the full `mariadb-operator-pr-review` pass and, where applicable, KIND
integration testing (`mariadb-operator-test`) before a merge decision. Do not promote a Tier 3
PR on the strength of its body.

### Do not include as-is

Superseded, draft/WIP, untested, huge/diverged, or bot/maintainer-driven. One line each, with the
reason — and where a surviving vehicle exists, name it.

## Step 6 — Deliver

Render the ranking as GitHub-flavored Markdown, clean enough to drop into a comment or issue:

```markdown
Ranking of open PRs for <target: e.g. release PR #<n> / main / milestone X>.
Internal only — no GitHub interaction.

**How to read this:** ... (target, scope, exclusions, landing mechanics, scoring summary)

## Tier 1 — Ready to land

| # | PR | Risk | Landing | Why it qualifies |
|---|---|---|---|---|
| 1 | #NNNN Title | 🟢 LOW | merge as-is | ... |

## Tier 2 — Good candidates after a focused review

| # | PR | Risk | Gate |
|---|---|---|---|

## Tier 3 — Worthwhile, needs deep scrutiny

| # | PR | Risk | Why it needs scrutiny |
|---|---|---|---|

## Do not include as-is

- **#NNNN** — reason.

**Bottom line:** ...
```

Match the risk emoji in every row. Do not invent scores or percentages — the tiers and the
per-PR reason are the deliverable. State what was verified (diff read vs. metadata only) and
what was not (e.g. "integration tests not run"), and close with a bottom line naming the
highest-value Tier 1 features and the Tier 3 items that would actually change core behaviour.

**By default, deliver the ranking in the response / on the issue that asked for it — do not post
it to GitHub.** Post it (e.g. `gh pr comment`, using the access method from § GitHub credentials)
only when the user explicitly asks you to, and confirm the exact text with them first.

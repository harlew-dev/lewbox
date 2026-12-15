# The audit folder

Read when writing an audit's `README.md` (whole, area or `--changes`), an issue file, the coverage table or the drift section, or briefing a reviewer or verifier.

```
.agents/audits/<YYYY-MM-DD>/
  README.md                 summary, coverage, drift, checks for you, Your call, rejected leads
  plan/
    README.md               the phased fix plan (`plan` template)
    phases/01-<slug>.md     one phase, one reviewable commit, ending in Goals
  FINDINGS.md               written by `build` while fixing, one `## Phase NN` section per phase
  screenshots/              `build`'s evidence for UI fixes
  read/                     `--fix` hand-off: questions.md, progress.md
  issues/
    01-cross-tenant-project-delete.md
    02-unknown-json-fields-accepted.md
```

The issues are the evidence; `plan/README.md` is what gets built. Keep them apart so the plan stays readable and each issue can be long.

The plan folder follows the `plan` templates exactly: a README with the overview, shared design, phases table, plan-level Decisions and Goals, and one file per phase in `phases/`. Each phase's **Goals** prove that phase's issues are fixed (their reproductions no longer work and their replay tests pass) and are ticked by `build`'s orchestrator with the evidence in `FINDINGS.md`. `/build <path to plan/README.md>` builds it.

A `--changes` audit writes `.agents/audits/<YYYY-MM-DD>-changes/` (`-changes-2`… for repeats): the same `README.md` and `issues/`, no plan folder.

## README.md

```markdown
# Audit <YYYY-MM-DD>

Scope: <whole project | area http | skill enumeration> (<complete | partial: why>). Skills version: <from .ai/skills.json>.
Previous audit: [<date>](../<date>/README.md) | none. Plan: [plan/README.md](plan/README.md). Mode: report | --fix.
Source: <commit>, <clean | uncommitted changes>. Checks run: <command: result>, or "none".

## Summary

| Area | Critical | High | Medium | Low | Nit | Needs validation |
| --- | --- | --- | --- | --- | --- | --- |
| http | 0 | 1 | 3 | 4 | 1 | 1 |
| **Total** | 0 | 1 | 3 | 4 | 1 | 1 |

## Issues

| # | Severity | Area | Issue | Status |
| --- | --- | --- | --- | --- |
| [01](issues/01-cross-tenant-project-delete.md) | **High** | http | **Any member can delete another tenant's project** | open |
| [04](issues/04-proxy-strips-origin.md) | Needs validation | middleware | The Origin check relies on a proxy header not set in the repo | open |

## Coverage

| Area or hunt | Skill | Result | Read |
| --- | --- | --- | --- |
| http | `backend/api` | issue: 01, 02 | `internal/http/**` (14 files) |
| http | `security/rate-limits` | checked | `internal/http/limits.go` |
| email | `production/email` | not applicable: the app sends no mail | |
| Feature abuse | | deferred: exports need a running worker | |

Coverage critic: <what it found and what was done with it>, or "not run (scoped audit)".

## Drift since <previous date>

- New: [03](issues/03-....md), [07](issues/07-....md).
- Fixed since: <previous issue link> <one line each>.
- Still open: <previous issue link> → [05](issues/05-....md).
- Re-checked because the code changed: <previous issue link> → <outcome>.

## Checks for you

| # | Missing fact | Safe check |
| --- | --- | --- |
| [04](issues/04-proxy-strips-origin.md) | Whether the production proxy forwards the `Origin` header | Ask whoever runs the proxy, or read its config: is `Origin` passed through unchanged? |

## Your call

| # | Question | Recommendation |
| --- | --- | --- |
| [05](issues/05-....md) | Lists return bare arrays, not the page envelope. Fix, or accept as a deviation? | Accept: the mobile app depends on it. Record it in `.ai/rules/http.md` |

## Rejected leads

| Fingerprint | Claim | Why rejected |
| --- | --- | --- |
| `http/export-missing-tenant` | Export reads another tenant's rows | `ExportQuery` joins through membership (`internal/store/export.go:31`) |
```

## A `--changes` audit

The same README and issue files, with three differences:

- The header drops the previous-audit and plan links, and `Source:` becomes `Base: <ref> (<sha>), <n> changed files (<clean | uncommitted>)`.
- Coverage holds one row per area or reference the changed files route to, plus the obvious-things sweep; there is no drift section and no coverage critic.
- A **Seen outside the change** list follows Issues: pre-existing leads near the change, one line each with `file:line`, named as work for a full audit rather than issues.

Issue files are unchanged, except that only a finding on the changed lines or what they newly expose is an issue.

## An issue file

`issues/<nn>-<slug>.md`: two-digit number (three past 99), then a few words in kebab case. One file per confirmed or needs-validation issue; rejected leads live only in the README.

```markdown
---
id: 01
fingerprint: http/project-delete-missing-tenant
outcome: confirmed
severity: High
area: http
skills: [authorisation, api]
status: open
verified: independent
---

# Any member can delete another tenant's project

**Rule:** `security/authorisation`: the tenant comes from the authenticated context; `backend/api`: child IDs are scoped to the tenant.

**Breach:** a signed-in member of tenant A (attacker) sends `DELETE /api/projects/{id}` with tenant B's project ID;
the tenant check (the control) is missing, so tenant B's project (affected) is deleted.

**Evidence:** `internal/http/projects.go:88` loads the project by public ID alone, then deletes it. Confirmed by a local
probe with two dummy tenants: 204, and tenant B's row is gone.

**Fix:** load the project with `WHERE public_id = ? AND tenant_id = ?` using the tenant from the request context, and
answer the same 404 as a missing project.

**Verify:** a test where a member of one tenant deletes another tenant's project and gets the same 404 as a missing one.
```

- **fingerprint** names the root cause in a few stable words (`<area>/<what-is-wrong>`), never a line number, issue number or severity. The same root cause keeps the same fingerprint in every audit and every outcome.
- **outcome** is `confirmed` or `needs-validation`. A needs-validation issue has no `severity`, replaces **Breach** and **Fix** with **Missing fact** and **Safe check**, and keeps **Evidence** for the part that is traced.
- **status** is `open`, `fixed` (add `fixed_in: <short sha>`), or `accepted` (add `accepted: <date and reason>`, matching the note in the rule).
- **verified** is `independent` (a reviewer that didn't find it) or `self` (no sub-agents available). Required for Critical, High and Medium.
- **Breach** is required for every security issue: attacker, what they send or do, the missing or bypassed control, who or what is affected. A consistency issue has no Breach line and is Low.
- **Evidence** is a path and line, or a command and its output. Several instances: the count and up to three paths.
- **Fix** says what to change and where, not how to type it. **Verify** names the test that would have caught it.
- Bold Critical, High and Medium rows in the README table, as in `build`'s severity table.

## Briefing an area reviewer

```text
You are a read-only reviewer for the <area> area of <repo>. Do not edit, create or delete any file in the repository,
and do not contact any deployed system or use real credentials.

Read .ai/rules/<area>.md, then load these skills in full: <skills>. Check the code matching <globs> against each skill's
numbered rules and its Pre-merge checklist. The project's own notes below the rule's managed block override the skills,
unless they weaken a security rule: report those as "Your call".

For every lead return: a fingerprint (<area>/<what-is-wrong>), a one-line title, the outcome you propose (confirmed or
needs-validation), evidence (path:line, or a count and up to three paths), the rule (skill and rule), the breach for a
security lead (attacker, input, control, affected), the fix and how to verify it, or for needs-validation the exact
missing fact and a safe check. A skill deviation with no breach is a consistency lead, not a security one. If another
layer already prevents an attack, say which. Group repeats. Also list skills with nothing to check.
```

## Briefing a verifier

```text
You did not find this issue. Try to disprove it. Read every cited file and line yourself, and the controls around the
path: validation, identity, authorisation, tenant scope, framework defaults. Run nothing against deployed systems; a
local probe with dummy data is fine if it settles the question.

Return exactly one outcome:
- confirmed: the path holds end to end and nothing visible prevents it. Correct the evidence, breach and severity if
  they overstate what the code shows.
- needs-validation: the path is real but one decisive fact is out of reach. Name it and a safe check.
- rejected: the code or a visible control disproves it. Say which, with path:line.

<the issue: title, fingerprint, claim, evidence, files>
```

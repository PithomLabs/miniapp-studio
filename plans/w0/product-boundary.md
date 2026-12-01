# W0 Record — Product Boundary (Finding A, frozen)

Date: 2026-12-01. Status: frozen product decision; changes require a
new review, not a quiet edit.

## The boundary

Miniapp Studio is a domain-agnostic software-development and DevOps
orchestrator. It automates the path from human intent (Box/Slack)
through agent investigation, planning, approval, implementation,
GitHub PR, human merge, Fly Machines deployment, and handoff. Its
responsibility ends at deployment and handoff. It does not run live
business transactions or operate deployed miniapps as an ongoing
business-process runtime.

Binding rules (from roadmap8, restated as the frozen record):

1. Plans are software-development/DevOps plans, never compositions
   of pre-existing miniapp capabilities to be executed as business
   operations.
2. Miniapps are the delivered software, versioned in GitHub and
   operated by humans after handoff — not a runtime Studio manages.
3. GitHub review + merge is the human code authority; Studio never
   merges or bypasses protection.
4. Studio deploys only verified human-merged revisions, verifies
   deployment health per the release gate, and hands over.
5. Model output is never authorization; the agent never approves,
   merges, deploys, or expands its own scope.

## Wording scrub audit (this run, agent shell)

Command (repo root, read-only):

```bash
grep -rn -i "miniapps are the hands\|as the hands\|business-process executor\|operate the deployed\|operate.*miniapp.*after deploy" --include="*.md" plans/ docs/ README.md PRINCIPLES.md AGENTS*.md | grep -v roadmap8 | grep -v plan_sprite | grep -v plan2_sprite
```

Result: no matches. The metaphor does not appear in plans/, docs/,
or root policy files outside the roadmap8 family itself, which
already states the software-factory boundary. Standing rule for new
docs: never describe Studio as running, operating, or executing
deployed miniapps; describe delivery, deployment verification, and
handoff only.

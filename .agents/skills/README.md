# Agent skills

Tool-agnostic playbooks for AI agents. Each folder holds a `SKILL.md` with YAML front
matter (`name`, `description`) followed by instructions. Claude Code loads them via
the `.claude/skills` symlink; other agents should open the matching file as instructed
in `AGENTS.md` §3.

| Skill | Use when |
| ----- | -------- |
| `spec-authoring` | Writing or changing any document in `docs/` |
| `architecture-decision` | Making/changing an architecture or technology decision |
| `consistency-review` | Checking docs, contract, schema, and code agree |
| `api-contract` | Adding/changing HTTP endpoints |
| `database-migration` | Adding/changing tables, columns, indexes |
| `backend-module` | Creating or modifying a Go module |
| `frontend-feature` | Creating or modifying a Next.js feature |
| `financial-logic` | Anything touching money, totals, budgets, allocations, reports |
| `ui-design` | Design tokens, screens, the clickable prototype, UX changes |

Skills never override the constitution. When a skill and a higher-ranked document
disagree, follow the document and fix the skill.

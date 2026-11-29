# Installing the `zmanim` skill

`skills/zmanim/` is a plain [Agent Skills](https://agentskills.io/specification)
directory: a `SKILL.md` plus two installers. Any agent that implements the
spec finds it by scanning directories for `SKILL.md`.

Two things are needed, in this order:

1. **The skill** — `skills/zmanim/` (this directory) in a location your agent scans.
2. **The `zmanim` binary** — the skill is a wrapper around the CLI. Install it
   once per machine (or per cloud session):

   ```sh
   # macOS / Linux / Git Bash
   curl -fsSL https://raw.githubusercontent.com/lstep/jewish-zmanim/main/skills/zmanim/install.sh | sh

   # Windows PowerShell
   irm https://raw.githubusercontent.com/lstep/jewish-zmanim/main/skills/zmanim/install.ps1 | iex

   # or, with Go 1.23+
   go install github.com/lstep/jewish-zmanim/cmd/zmanim@latest
   ```

   Verify with `zmanim --version`. The skill's own §1 walks the agent through
   this, so a machine with network access needs no manual step.

## Fast path (any supported agent)

The `skills` CLI writes the skill into the right directory for you:

```sh
npx skills add lstep/jewish-zmanim@zmanim -a claude-code   # one agent
npx skills add lstep/jewish-zmanim@zmanim -g               # every detected agent, global
```

`-a` (or `--agent`) accepts: `claude-code`, `codex`, `opencode`, `pi`,
`hermes-agent`, `devin`, and [many more](https://github.com/vercel-labs/skills/blob/main/docs/agents.md).

The skill is also listed in the directory:

- Browse: <https://skills.sh/lstep/jewish-zmanim/zmanim>
- Search from the CLI: `npx skills find zmanim`
- Pre-flight before publishing changes: `npx skills add lstep/jewish-zmanim --list`
  (clones and lists discovered skills without installing)

Directory ranking comes from anonymous install telemetry, which the CLI
sends by default; `DISABLE_TELEMETRY=1` or `DO_NOT_TRACK=1` turns it off.

## Where each agent looks

| Agent | User / global | Project |
|---|---|---|
| Claude Code | `~/.claude/skills/zmanim/` | `.claude/skills/zmanim/` |
| Codex | `~/.agents/skills/zmanim/` | `.agents/skills/zmanim/` |
| OpenCode | `~/.config/opencode/skills/zmanim/` | `.opencode/skills/zmanim/` |
| Pi | `~/.pi/agent/skills/zmanim/` | `.pi/skills/zmanim/` |
| Hermes | `~/.hermes/skills/zmanim/` | `.hermes/skills/zmanim/` |
| Devin | `~/.config/devin/skills/zmanim/` (Terminal) | `.agents/skills/zmanim/` |
| ChatGPT | Plugin Directory → Skills | — (workspace-scoped) |

Details and quirks per agent below. Copy-then-verify is always:

```sh
cp -R skills/zmanim <target>/zmanim
```

## Claude Code

```sh
mkdir -p ~/.claude/skills
cp -R skills/zmanim ~/.claude/skills/zmanim
claude plugin validate ~/.claude/skills   # frontmatter check (v2.1.233+)
```

Or use the `/skills` manager inside Claude Code. Project skills in
`.claude/skills/` ship with the repo, so anyone who clones it gets the skill.
Name collisions resolve enterprise → personal → project. Do not name the
folder `synced`: `~/.claude/skills/synced/` is reserved for skills downloaded
from claude.ai.

## ChatGPT

Skills in ChatGPT are workspace-scoped, not filesystem-scoped:

1. Open the **Plugin Directory** and select the **Skills** tab.
2. **Add** → **Upload from your computer**, and upload a ZIP whose top level is
   the skill directory itself (`zmanim/SKILL.md`, not `SKILL.md` at the root).
3. Or **Add** → **Create with chat** and paste the contents of `SKILL.md`.

Build the ZIP from a clone of this repo:

```sh
cd skills && zip -r zmanim.zip zmanim
```

ChatGPT runs skills in its own sandbox, so the `zmanim` binary must be
reachable there (the skill's §1 tries `go install` / release download). On a
locked-down network, ask ChatGPT to run the commands but expect the download
to be blocked; file-based agents (below) are the better fit.

For distribution inside an organization, package the skill as a **plugin** —
the Plugin Directory is shared by ChatGPT and Codex.

## Codex (CLI / IDE / ChatGPT desktop)

```sh
mkdir -p ~/.agents/skills
cp -R skills/zmanim ~/.agents/skills/zmanim
```

Codex scans `.agents/skills` in the working directory and every directory up to
the repository root, plus `$HOME/.agents/skills` and `/etc/codex/skills`.
Newly added skills are picked up automatically; restart Codex if one does not
appear. Codex also ships `$skill-installer`, which pulls curated skills and
accepts a repository path.

## OpenCode

```sh
mkdir -p ~/.config/opencode/skills
cp -R skills/zmanim ~/.config/opencode/skills/zmanim
```

Precedence: explicit `skills` entries in `opencode.json(c)`, then
`.opencode/skills`, then `~/.config/opencode/skills`, then the compatibility
directories `~/.claude/skills`, `~/.agents/skills`, `.claude/skills`,
`.agents/skills`. So an existing Claude Code or Codex install is often already
visible to OpenCode — no copy needed.

## Pi

```sh
mkdir -p ~/.pi/agent/skills
cp -R skills/zmanim ~/.pi/agent/skills/zmanim
```

Pi also reads `~/.agents/skills/` and project `.pi/skills/` or
`.agents/skills/` (ancestors up to the repository root). Run `/reload` after
adding a skill, and force it with `/skill:zmanim` if the model does not pick it
up on its own.

## Hermes

```sh
hermes skills install \
  https://raw.githubusercontent.com/lstep/jewish-zmanim/main/skills/zmanim/SKILL.md \
  --name zmanim
```

Or copy directly into the primary directory `~/.hermes/skills/zmanim/` (project
scope: `.hermes/skills/`). Hermes runs a security scan on hub installs and can
also search the `skills.sh` registry directly:
`hermes skills search zmanim --source skills-sh`.

## Devin

Commit the skill to the repository Devin works on — Devin scans cloned repos
and always uses the version on the current branch:

```sh
mkdir -p .agents/skills
cp -R skills/zmanim .agents/skills/zmanim
```

Devin's skill discovery also covers `.devin/skills/`, `.claude/skills/`,
`.github/skills/`, and `.cognition/skills/`. To share a skill across all
sessions without a repository, use the **Customize → Skills** tab in the web
app (scope: Myself, Organization, or Enterprise) and paste `SKILL.md`, or
install it as a plugin. Devin for Terminal uses `~/.config/devin/skills/`.

## Verifying the install

Ask the agent for something that must hit the skill and check the answer:

```text
zmanim zmanim 2024-04-23 --city Paris --json
```

Correct output includes `netz`/`shkiah` and the full method list. If the agent
answers without running the CLI, the skill was not discovered — check the
directory name matches `name: zmanim` in the frontmatter, then reload the
agent.

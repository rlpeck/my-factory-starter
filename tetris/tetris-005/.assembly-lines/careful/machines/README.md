# Machine configuration

Each folder is one machine's harness configuration directory. Edit its
`AGENTS.md` to change its instructions, including the validator's lens.
The factory supplies seed, plan and run-folder paths, current work, findings, and JSON
result fields. It does not supply the machine's role or quality rules.

`machine.json` has three optional fields:

- `harness`: an executable name or absolute path; defaults to `pi`.
- `model`: passed as `--model` when nonempty. An empty value uses the
  harness's own default. Select a model available to your account.
- `api_key_env`: the provider's API-key environment variable. Defaults to
  `ANTHROPIC_API_KEY` for Pi/Claude and `CODEX_API_KEY` for Codex. For a
  different Pi provider, set its variable here and use a provider-qualified
  model such as `provider/model-id`.

Pi-compatible executable wrappers use Pi's invocation. Executables named
`claude` or `codex` use their respective adapters. Bare executable names
resolve through PATH; paths should be absolute.

## Login setup

The factory does not copy logins automatically. Copy a login separately
for every machine that uses it, or export the provider key named in that
machine's configuration. For example, for the default Pi machines, from
the repository root:

```sh
for machine in planner doer validator; do
  install -m 600 ~/.pi/agent/auth.json "tetris/tetris-005/.assembly-lines/careful/machines/$machine/auth.json"
  git check-ignore "tetris/tetris-005/.assembly-lines/careful/machines/$machine/auth.json"
done
```

Each folder's allowlist `.gitignore` excludes logins, sessions, logs, and
caches. Never add a login with `git add -f`. A refreshed copied login can
expire independently; copy it again if the harness cannot sign in.
The factory checks every machine named by the line for a login or configured key before
calling any machine. Login contents remain opaque to the factory.

## Harness isolation

| Harness | Configuration | Instructions | Login |
| --- | --- | --- | --- |
| Pi | `PI_CODING_AGENT_DIR` | explicit `--append-system-prompt AGENTS.md`, `--no-context-files` | `auth.json` |
| Claude Code | `CLAUDE_CONFIG_DIR`, `--setting-sources user` | `CLAUDE.md` imports `AGENTS.md` | `.credentials.json` |
| Codex | `CODEX_HOME`, project instructions disabled | global `AGENTS.md` in that folder | `auth.json` |

The supplied `CLAUDE.md` and `config.toml` prepare each folder for a harness
switch. Codex uses file-based credentials and a workspace-write sandbox.
Native harness settings may also be edited in the machine's folder.
Configuration and instructions in or above the target are not loaded as
machine instructions. The target remains the working directory.
Codex's project-instruction limit is described in its
[official configuration reference](https://developers.openai.com/codex/config-reference/).

The public launcher resolves the factory executable from its own location.
`--target <folder> --line careful` selects this target’s graph and machine
folders together. Relative target and seed paths use the caller’s working directory. Edit the DOT graph to change the route, and edit each
machine's configuration and instructions to change what it does.

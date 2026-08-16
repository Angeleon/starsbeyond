#!/usr/bin/env bash
# Install the starsbeyond agent plugin (skills + MCP servers) for any
# supporting coding agent. Skills use the open Agent Skills format (SKILL.md);
# MCP servers speak the vendor-neutral Model Context Protocol.
#
# Usage: install.sh [generic|opencode|claude|all] [--project]
#   generic   skills -> ~/.agents/skills, print MCP config for manual setup
#   opencode  skills -> ~/.agents/skills, MCP -> ~/.config/opencode/opencode.json
#   claude    skills -> ~/.claude/skills, MCP -> user scope via `claude mcp add`
#   all       every client detected on this machine (default)
#   --project install into the current directory instead of globally
#             (.agents/skills or .claude/skills, ./opencode.json, ./.mcp.json)
set -euo pipefail

PLUGIN_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$PLUGIN_DIR/.." && pwd)"
AGENT_CMD="$PLUGIN_DIR/mcp/mcp-agent.sh"
PLANNER_CMD="$PLUGIN_DIR/mcp/mcp-planner.sh"

TARGET="all"
SCOPE="global"
for arg in "$@"; do
  case "$arg" in
    generic|opencode|claude|all) TARGET="$arg" ;;
    --project) SCOPE="project" ;;
    -h|--help) sed -n '2,12p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "unknown argument: $arg (see --help)" >&2; exit 1 ;;
  esac
done

command -v go >/dev/null || { echo "go is required to build the MCP servers" >&2; exit 1; }

echo "Building MCP servers..."
(cd "$ROOT" && go build -o bin/mcp-agent ./cmd/mcp-agent && go build -o bin/mcp-planner ./cmd/mcp-planner)

link_skills() { # $1 = destination skills dir
  mkdir -p "$1"
  local s
  for s in "$PLUGIN_DIR"/skills/*/; do
    ln -sfn "${s%/}" "$1/$(basename "$s")"
    echo "  skill $(basename "$s") -> $1"
  done
}

merge_opencode_json() { # $1 = opencode.json path
  command -v jq >/dev/null || { echo "jq is required to edit $1" >&2; exit 1; }
  mkdir -p "$(dirname "$1")"
  [ -f "$1" ] || echo '{"$schema": "https://opencode.ai/config.json"}' > "$1"
  local tmp
  tmp="$(mktemp)"
  jq --arg a "$AGENT_CMD" --arg p "$PLANNER_CMD" '
    .mcp["starsbeyond-agent"]   = {type: "local", command: [$a], enabled: true} |
    .mcp["starsbeyond-planner"] = {type: "local", command: [$p], enabled: true}
  ' "$1" > "$tmp" && mv "$tmp" "$1"
  echo "  mcp servers -> $1"
}

merge_claude_project_mcp() { # $1 = .mcp.json path
  command -v jq >/dev/null || { echo "jq is required to edit $1" >&2; exit 1; }
  [ -f "$1" ] || echo '{}' > "$1"
  local tmp
  tmp="$(mktemp)"
  jq --arg a "$AGENT_CMD" --arg p "$PLANNER_CMD" '
    .mcpServers["starsbeyond-agent"]   = {command: $a} |
    .mcpServers["starsbeyond-planner"] = {command: $p}
  ' "$1" > "$tmp" && mv "$tmp" "$1"
  echo "  mcp servers -> $1"
}

print_generic_mcp() {
  cat <<EOF
  Configure these stdio MCP servers in your client (no extra env needed;
  the launchers read the repo .env and default to local MongoDB):
    starsbeyond-agent:   $AGENT_CMD
    starsbeyond-planner: $PLANNER_CMD
EOF
}

want() { [ "$TARGET" = "$1" ] || { [ "$TARGET" = all ] && command -v "$2" >/dev/null; }; }

did_anything=false

if want opencode opencode; then
  echo "OpenCode:"
  if [ "$SCOPE" = project ]; then
    link_skills "$PWD/.agents/skills"
    merge_opencode_json "$PWD/opencode.json"
  else
    link_skills "$HOME/.agents/skills"
    merge_opencode_json "${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.json"
  fi
  did_anything=true
fi

if want claude claude; then
  echo "Claude Code:"
  if [ "$SCOPE" = project ]; then
    link_skills "$PWD/.claude/skills"
    merge_claude_project_mcp "$PWD/.mcp.json"
  else
    link_skills "$HOME/.claude/skills"
    if command -v claude >/dev/null; then
      claude mcp add --scope user starsbeyond-agent -- "$AGENT_CMD" >/dev/null
      claude mcp add --scope user starsbeyond-planner -- "$PLANNER_CMD" >/dev/null
      echo "  mcp servers -> claude user scope"
    else
      print_generic_mcp
    fi
  fi
  did_anything=true
fi

if [ "$TARGET" = generic ] || { [ "$TARGET" = all ] && [ "$did_anything" = false ]; }; then
  echo "Generic (Agent Skills standard):"
  if [ "$SCOPE" = project ]; then
    link_skills "$PWD/.agents/skills"
  else
    link_skills "$HOME/.agents/skills"
  fi
  print_generic_mcp
fi

echo "Done. Skills are symlinked, so 'git pull' in $ROOT updates them in place."

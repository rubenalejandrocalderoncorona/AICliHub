#!/usr/bin/env bash
set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
HOOKS_DST="$HOME/.claude/hooks"
SETTINGS="$HOME/.claude/settings.json"

echo "AICliHub installer"
echo "────────────────────────────────────────"

# ── 1. Install hooks ──────────────────────────────────────────────────────
echo "Installing hooks to $HOOKS_DST …"
mkdir -p "$HOOKS_DST"
cp "$REPO_DIR/hooks/claude-alert-dispatcher.sh" "$HOOKS_DST/"
cp "$REPO_DIR/hooks/claude-notify.sh"           "$HOOKS_DST/"
cp "$REPO_DIR/hooks/toggle-approve-all.sh"      "$HOOKS_DST/"
cp "$REPO_DIR/hooks/approve-all-pending.sh"     "$HOOKS_DST/"
chmod +x "$HOOKS_DST/"*.sh

# ── 2. Write default hub config (timeout = 300s) ─────────────────────────
if [ ! -f "$HOOKS_DST/config.json" ]; then
  printf '{"hookTimeoutSeconds":300}\n' > "$HOOKS_DST/config.json"
  echo "  Created $HOOKS_DST/config.json (timeout=300s)"
else
  echo "  $HOOKS_DST/config.json already exists — not overwriting"
fi

# ── 3. Merge hook registrations into ~/.claude/settings.json ─────────────
if ! command -v jq &>/dev/null; then
  echo "⚠  jq not found — skipping settings.json merge. Install jq and re-run."
else
  HOOK_CMD="$HOOKS_DST/claude-notify.sh"

  PATCH=$(cat <<JSON
{
  "hooks": {
    "SessionStart":      [{"matcher":"","hooks":[{"type":"command","command":"$HOOK_CMD","async":true}]}],
    "Stop":              [{"matcher":"","hooks":[{"type":"command","command":"$HOOK_CMD","async":true}]}],
    "PostToolUse":       [{"matcher":"","hooks":[{"type":"command","command":"$HOOK_CMD","async":true}]}],
    "PermissionRequest": [{"matcher":"","hooks":[{"type":"command","command":"$HOOK_CMD"}]}],
    "PreToolUse":        [
      {"matcher":"AskUserQuestion","hooks":[{"type":"command","command":"$HOOK_CMD"}]},
      {"matcher":"",              "hooks":[{"type":"command","command":"$HOOK_CMD","async":true}]}
    ]
  }
}
JSON
)

  if [ -f "$SETTINGS" ]; then
    MERGED=$(jq -s '.[0] * .[1]' "$SETTINGS" <(echo "$PATCH"))
  else
    MERGED="$PATCH"
    mkdir -p "$(dirname "$SETTINGS")"
  fi

  echo "$MERGED" > "$SETTINGS"
  echo "  Updated $SETTINGS with hook registrations"
fi

echo ""
echo "✓ Done. Start the hub server with:"
echo "    cd $REPO_DIR && make server"
echo "    cd $REPO_DIR && make web-dev"
echo "  Or build the macOS app:"
echo "    cd $REPO_DIR && make macos-app"

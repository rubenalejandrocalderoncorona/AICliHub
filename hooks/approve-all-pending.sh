#!/usr/bin/env bash
# approve-all-pending.sh
# Approves all currently pending Claude Code permission notifications at once.
# Each pending PermissionRequest dispatcher registers a FIFO in ~/.claude/hooks/pending/.
# Writing "Approve" into each FIFO unblocks the waiting dispatcher, which then
# emits allow JSON back to its Claude Code session.
#
# Bind to a keyboard shortcut via the "Claude Approve-Pending" Automator Service.

PENDING_DIR="$HOME/.claude/hooks/pending"
ALERTER="/opt/homebrew/bin/alerter"

if [ ! -d "$PENDING_DIR" ]; then
  exit 0
fi

COUNT=0
for FIFO in "$PENDING_DIR"/*; do
  [ -p "$FIFO" ] || continue
  echo "Approve" > "$FIFO" &
  COUNT=$((COUNT + 1))
done

if [ "$COUNT" -gt 0 ]; then
  afplay /System/Library/Sounds/Glass.aiff 2>/dev/null || true
  "$ALERTER" \
    --title "Claude — Approved" \
    --message "$COUNT permission request(s) approved" \
    --close-label "OK" \
    --sender com.apple.Terminal \
    --timeout 3 \
    2>/dev/null &
fi

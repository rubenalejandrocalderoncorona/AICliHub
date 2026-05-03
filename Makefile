.PHONY: all server tui web macos-app install clean

APP_NAME     := AICliHub
APP_DIR      := /Applications/$(APP_NAME).app
SERVER_BIN   := apps/server/bin/aicilhub-server
TUI_BIN      := apps/tui/bin/aicilhub-tui
WEBVIEW_BIN  := apps/macos/bin/aicilhub-webview

all: server tui web

# ── Go server ──────────────────────────────────────────────────────────────
server:
	@echo "Building Go server…"
	@mkdir -p apps/server/bin
	cd apps/server && go build -o bin/aicilhub-server ./cmd/server

# ── TUI ───────────────────────────────────────────────────────────────────
tui:
	@echo "Building TUI…"
	@mkdir -p apps/tui/bin
	cd apps/tui && go build -o bin/aicilhub-tui ./cmd/tui

# ── Web ───────────────────────────────────────────────────────────────────
web:
	@echo "Building Next.js web UI…"
	cd apps/web && npm run build

web-dev:
	cd apps/web && npm run dev

# ── macOS app ─────────────────────────────────────────────────────────────
macos-app: server web
	@echo "Compiling Swift launcher…"
	@mkdir -p apps/macos/bin
	swiftc $(CURDIR)/apps/macos/webview.swift \
	  -framework Cocoa -framework WebKit \
	  -o $(CURDIR)/$(WEBVIEW_BIN)

	@echo "Assembling $(APP_NAME).app bundle…"
	@rm -rf "$(APP_DIR)"
	@mkdir -p "$(APP_DIR)/Contents/MacOS"
	@mkdir -p "$(APP_DIR)/Contents/Resources/web"

	@cp apps/macos/Info.plist "$(APP_DIR)/Contents/"

	@printf '#!/usr/bin/env bash\nDIR="$$(dirname "$$0")"\nexec "$$DIR/aicilhub-webview"\n' \
	  > "$(APP_DIR)/Contents/MacOS/aicilhub-launcher"
	@chmod +x "$(APP_DIR)/Contents/MacOS/aicilhub-launcher"

	@cp $(CURDIR)/$(WEBVIEW_BIN)  "$(APP_DIR)/Contents/MacOS/aicilhub-webview"
	@cp $(CURDIR)/$(SERVER_BIN)   "$(APP_DIR)/Contents/MacOS/aicilhub-server"

	# Bundle Next.js production build (use next dist binary, not .bin symlink)
	@cp -r $(CURDIR)/apps/web/.next             "$(APP_DIR)/Contents/Resources/web/.next"
	@cp -r $(CURDIR)/apps/web/node_modules      "$(APP_DIR)/Contents/Resources/web/node_modules"
	@cp    $(CURDIR)/apps/web/package.json       "$(APP_DIR)/Contents/Resources/web/package.json"

	@codesign --force --deep --sign - "$(APP_DIR)" 2>/dev/null || true
	@echo "✓ $(APP_DIR) ready — run: open $(APP_DIR)"

# ── Install hooks ─────────────────────────────────────────────────────────
install:
	@echo "Installing AICliHub hooks to ~/.claude/hooks/…"
	@mkdir -p "$$HOME/.claude/hooks"
	@cp hooks/claude-alert-dispatcher.sh "$$HOME/.claude/hooks/claude-alert-dispatcher.sh"
	@cp hooks/claude-notify.sh           "$$HOME/.claude/hooks/claude-notify.sh"
	@cp hooks/toggle-approve-all.sh      "$$HOME/.claude/hooks/toggle-approve-all.sh"
	@cp hooks/approve-all-pending.sh     "$$HOME/.claude/hooks/approve-all-pending.sh"
	@chmod +x "$$HOME/.claude/hooks/"*.sh
	@# Write default config if not present
	@if [ ! -f "$$HOME/.claude/hooks/config.json" ]; then \
	  printf '{"hookTimeoutSeconds":300}\n' > "$$HOME/.claude/hooks/config.json"; \
	  echo "  Wrote default config.json (timeout=300s)"; \
	fi
	@echo "✓ Hooks installed"

# ── Clean ─────────────────────────────────────────────────────────────────
clean:
	rm -rf apps/server/bin apps/tui/bin apps/macos/bin apps/web/.next
	rm -rf "$(APP_DIR)"

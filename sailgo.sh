#!/bin/bash

# pmset disablesleep 1
# pgrep -fl 'sailing-go|cloudflared'
# curl -fsS https://testweather.themauris.org/health

# Start sailing-go and its Cloudflare Tunnel
# without disturbing Mauri's Stock Quotes.

HOME=/Users/richardmauri
cd "$HOME/projects/sailing-go" || exit 1

# BEGIN SUITE ACTIVITY ENV - managed by setup-suite-activity.sh
ACTIVITY_ENV="$HOME/projects/sailing-go/.activity.env"
if [[ ! -r "$ACTIVITY_ENV" ]]; then
  echo "Missing readable activity configuration: $ACTIVITY_ENV" >&2
  exit 1
fi
# Private file is generated with export-only assignments; never print it.
# shellcheck disable=SC1090
source "$ACTIVITY_ENV"
# END SUITE ACTIVITY ENV
# Stop only the sailing Go application.
pkill -x sailing-go 2>/dev/null || true

# Stop only the sailing Cloudflare Tunnel.
SAILING_TOKEN="$HOME/projects/sailing-go/.cloudflared/tunnel_token"

export SAILING_NAUTICAL_TILE_DIR="$HOME/projects/sailing-go/cache/nautical_tiles"

# Reviewed local POI inputs for ordinary startup; the server validates them.
export SAILING_POI_GENERATION="$HOME/projects/sailing-go/private/poi-california-2026-11-18.0/generation"
export SAILING_POI_WEBSITES_SHA256="7ba2c379c876d51bc702e4865e041e0ace0b4a149103f38da69b6e52f71f4206"
export SAILING_POI_MARINE_ASSET="$HOME/projects/sailing-go/assets/marine_places.json"


ps -axo pid=,command= | while read -r pid command; do
    if [[ "$command" == *"cloudflared tunnel run"* &&
          "$command" == *"$SAILING_TOKEN"* ]]; then
        kill "$pid"
    fi
done

# Start sailing-go.
nohup "$HOME/projects/sailing-go/sailing-go" -server \
  > "$HOME/projects/sailing-go/sailing-go.log" 2>&1 < /dev/null &

# Start only the sailing tunnel.
nohup "$HOME/Applications/cloudflared" tunnel run \
  --token-file "$SAILING_TOKEN" \
  > "$HOME/projects/sailing-go/.cloudflared/tunnel.log" 2>&1 < /dev/null &

disown -a

printf 'Started SailGo and its Cloudflare Tunnel.\n'
"$HOME/projects/sailing-go/sailing-go" --version


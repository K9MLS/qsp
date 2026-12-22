#!/bin/sh
# Regenerate docs/images/overview.png: a QSP server on this machine, four
# invented hotspots talking through it, and a photograph of its Overview.
# Run from the repository root. Needs Go, Python 3 with playwright and
# Pillow, and a Chromium for playwright.
set -eu

work=$(mktemp -d)
server= peers=
trap 'kill $server $peers 2>/dev/null || true; rm -rf "$work"' EXIT

go build -o "$work/qsp" ./cmd/qsp
"$work/qsp" -print-config > "$work/base.json"
printf 'demo-password\n' > "$work/peer.pass"
chmod 600 "$work/peer.pass"
python3 - "$work" <<'PY'
import json, sys
work = sys.argv[1]
c = json.load(open(work + "/base.json"))
c["server"]["listen_address"] = "127.0.0.1:18090"
c["database"]["dsn"] = work + "/qsp.db"
c["dmr"].update(enabled=True, forwarding=True, listen_address="127.0.0.1:62931",
                access={}, password_file=work + "/peer.pass")
json.dump(c, open(work + "/qsp.json", "w"), indent=1)
PY

"$work/qsp" -config "$work/qsp.json" > "$work/qsp.log" 2>&1 &
server=$!
sleep 2
# **A fresh server sends every page to setup** (ADR-0056) until it has an
# administrator, so the photograph was of the setup form. The one-time token
# is in the server's own log; one throwaway account is made with it, and the
# picture is still taken signed out, as any visitor sees the page.
token=$(sed -n 's/.*setup_token=\([0-9a-f]*\).*/\1/p' "$work/qsp.log" | head -1)
[ -n "$token" ] || { echo "no setup token in the log"; cat "$work/qsp.log"; exit 1; }
curl -sf --noproxy '*' -X POST -H 'Content-Type: application/json' \
  -d '{"token":"'"$token"'","username":"demo","password":"demo-password-for-a-screenshot"}' \
  http://127.0.0.1:18090/api/setup > /dev/null || { cat "$work/qsp.log"; exit 1; }
go run scripts/overview-screenshot/demo_peers.go -server 127.0.0.1:62931 \
  -password-file "$work/peer.pass" > "$work/peers.log" 2>&1 &
peers=$!

# The overs before the last take about half a minute.
until grep -q '^ready' "$work/peers.log"; do
  kill -0 $peers 2>/dev/null || { cat "$work/peers.log" "$work/qsp.log"; exit 1; }
  sleep 1
done
sleep 3
mkdir -p docs/images
python3 scripts/overview-screenshot/shoot.py http://127.0.0.1:18090/ docs/images/overview.png

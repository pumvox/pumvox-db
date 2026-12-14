#!/usr/bin/env bash
# A tour of the Pumvox API with curl and jq. Every call is a public read.
#   bash examples/curl.sh [mint]
set -euo pipefail
API="${PUMVOX_API:-https://pumvox.fun}/api"
MINT="${1:-$(curl -s "$API/films?action=board" | jq -r '.lists.now[0].mint')}"

echo "== the four screens, top three each"
curl -s "$API/films?action=board" | jq -r '.lists | to_entries[] | "\(.key): \([.value[:3][] | .symbol] | join(", "))"'

echo "== the coin's vital signs"
curl -s "$API/films?action=coin&mint=$MINT" | jq '{symbol, price, mcap, liquidity, holders, bonded, curve, top10: .audit.top10, mintOff: .audit.mintOff, freezeOff: .audit.freezeOff}'

echo "== what the dev holds right now"
curl -s "$API/films?action=dev&mint=$MINT" | jq '{dev, pct}'

echo "== the newest batch of trades"
curl -s "$API/films?action=reel&mint=$MINT&pages=1" | jq -r '.trades[:5][] | "\(.t / 1000 | todate)  \(if .buy then "buy " else "sell" end)  $\(.usd)  \(.w)"'

echo "== holders that share a funder"
curl -s "$API/films?action=holders&mint=$MINT" | jq -r '[.holders[] | select(.pool | not)][:50] | group_by(.funder) | map(select(length > 1 and .[0].funder != null)) | .[] | "\(length) holders funded by \(.[0].funder) hold \(map(.pct) | add)%"'

echo "== a quote for 0.1 SOL, nothing signed"
curl -s "$API/films?action=quote&mint=$MINT&side=buy&sol=0.1" | jq '{out, priceImpactPct, routes}'

echo "== the plans"
curl -s "$API/license?action=check" | jq '{ticker, directorMin, plans}'

#!/bin/sh
# Download the DB-IP Lite GeoIP databases (country + ASN, CC BY 4.0,
# attribution in the admin journal) into the server sources: they are
# embedded in the binary, same lifecycle as the server, and address origins
# are then resolved fully locally, with no outbound call in production.
# DB-IP publishes monthly: each build takes this month's edition, or last
# month's when it is not out yet. A download failure does not break the
# release: the journal simply shows unknown origins.
set -u

# Run from server/ by CI: move to the repository root.
cd "$(dirname "$0")/../.." || exit 0
DEST="server/internal/geoip/geoip"
mkdir -p "$DEST"

fetch() {
    name="$1"
    for month in "$(date -u +%Y-%m)" "$(date -u -d 'last month' +%Y-%m 2>/dev/null || date -u -v-1m +%Y-%m)"; do
        url="https://download.db-ip.com/free/dbip-${name}-lite-${month}.mmdb.gz"
        if curl -fsSL --max-time 120 "$url" | gunzip > "$DEST/dbip-${name}-lite.mmdb.tmp" \
                && [ -s "$DEST/dbip-${name}-lite.mmdb.tmp" ]; then
            mv "$DEST/dbip-${name}-lite.mmdb.tmp" "$DEST/dbip-${name}-lite.mmdb"
            echo "GeoIP ${name}: ${month} edition embedded ($(wc -c < "$DEST/dbip-${name}-lite.mmdb") bytes)."
            return 0
        fi
    done
    rm -f "$DEST/dbip-${name}-lite.mmdb.tmp"
    echo "GeoIP ${name}: download failed, origins unresolved for this release." >&2
    return 0
}

fetch country
fetch asn

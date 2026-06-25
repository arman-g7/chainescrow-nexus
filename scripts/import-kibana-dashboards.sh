#!/usr/bin/env sh
set -eu

KIBANA_URL="${KIBANA_URL:-http://localhost:5601}"
DASHBOARD_DIR="${DASHBOARD_DIR:-monitoring/elk/kibana/dashboards}"

for file in "$DASHBOARD_DIR"/*.ndjson; do
  [ -e "$file" ] || continue
  echo "Importing $file"
  curl -sS -X POST "$KIBANA_URL/api/saved_objects/_import?overwrite=true" \
    -H "kbn-xsrf: true" \
    --form file=@"$file"
done

#!/usr/bin/env bash
set -euo pipefail

SPEC="${1:-contracts/bk.openapi.yaml}"

echo "== Syntax lint =="
npx -y @redocly/cli@1.15.0 lint "$SPEC"

echo "== Required top-level governance marks =="
yq '.openapi == "3.1.0"' -e "$SPEC" >/dev/null
yq '.info."x-qapi-profile" == "3.3"' -e "$SPEC" >/dev/null
yq '.info."x-qapi-domain" == "os"' -e "$SPEC" >/dev/null

echo "== OAuth2 clientCredentials + scopes =="
yq '.components.securitySchemes.oauth2.type == "oauth2"' -e "$SPEC" >/dev/null
yq '.components.securitySchemes.oauth2.flows.clientCredentials.tokenUrl' -e "$SPEC" >/dev/null
for s in os.capabilities.read os.idempotency.check os.audit.write os.budget.write os.meter.write os.policy.read os.timebase.read; do
  yq ".components.securitySchemes.oauth2.flows.clientCredentials.scopes.\"$s\"" -e "$SPEC" >/dev/null
done

echo "== Every operation has x-qapi-domain & required headers =="
# 缺少 x-qapi-domain 的 operation
missing_domain=$(yq '.paths.*.* | select(has("operationId")) | select(has("x-qapi-domain")|not) | .operationId' -r "$SPEC" || true)
test -z "$missing_domain" || (echo "[FAIL] missing x-qapi-domain: $missing_domain" && exit 1)

# 缺少四个标准头的 operation
for H in X-QAPI-Version X-Tenant-Id X-Trace-Id X-Request-Id; do
  miss=$(yq --arg H "$H" '.paths.*.* | select(has("operationId")) | select( ((.parameters // []) | map(.name == $H) | any) | not ) | .operationId' -r "$SPEC" || true)
  test -z "$miss" || (echo "[FAIL] missing header $H in: $miss" && exit 1)
done

echo "== Idempotency-Key only required on write ops =="
# 写操作集合（POST）
post_ops=$(yq '.paths.*.post.operationId' -r "$SPEC")
for op in $post_ops; do
  has_idem=$(yq --arg op "$op" '.paths.*.post | select(.operationId==$op) | (.parameters // []) | map(.name=="Idempotency-Key") | any' -r "$SPEC")
  if [ "$has_idem" != "true" ]; then
    echo "[FAIL] write op without Idempotency-Key: $op"; exit 1
  fi
done

echo "== 429 must expose Retry-After via ErrorEnvelope headers =="
yq '.components.responses.ErrorEnvelope.headers."Retry-After"' -e "$SPEC" >/dev/null

echo "[OK] Contract checks passed."

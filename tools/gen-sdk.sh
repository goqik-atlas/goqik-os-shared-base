#!/usr/bin/env bash
set -euo pipefail
SPEC="${1:-contracts/bk.openapi.yaml}"

echo "Generate TypeScript (fetch)…"
npx -y @openapitools/openapi-generator-cli@7.7.0 generate \
  -i "$SPEC" -g typescript-fetch -o sdk/ts/generated \
  --additional-properties=supportsES6=true,useSingleRequestParameter=true,withInterfaces=true

echo "Generate Python…"
npx -y @openapitools/openapi-generator-cli@7.7.0 generate \
  -i "$SPEC" -g python -o sdk/py/generated \
  --additional-properties=packageName=qos_bk_gen

echo "Generate Go…"
npx -y @openapitools/openapi-generator-cli@7.7.0 generate \
  -i "$SPEC" -g go -o sdk/go/generated \
  --additional-properties=isGoSubmodule=true,enumClassPrefix=true,withGoCodegenComment=true

echo "[OK] SDKs generated."

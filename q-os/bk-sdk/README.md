Q-OS BK SDKs (Auto-Generated)Do NOT edit generated code. > This directory is maintained by CI from the canonical contract:Contract: contracts/bk.openapi.yamlWorkflow: .github/workflows/sdk-generate.ymlLayoutq-os/bk-sdk/├─ sdk/│  ├─ go/   # Go module (auto-generated)│  ├─ ts/   # TypeScript (typescript-fetch)│  └─ py/   # Python package (qos_bk_gen)└─ README.mdContract-First PrincipleBK (Base Kernel) is the shared foundation. This SDK is an adapter layer generated from the single source of truth (SSOT) contract.No business logic shall live here.RegenerationAuto: Triggered by CI when Contract-Guard passes or a version tag is pushed.Manual: Run locally if needed (requires global installation of openapi-generator-cli):npm i -g @openapitools/openapi-generator-cli@7.7.0

# Go
openapi-generator-cli generate -i contracts/bk.openapi.yaml -g go -o q-os/bk-sdk/sdk/go \
  --additional-properties=isGoSubmodule=true,enumClassPrefix=true,withGoCodegenComment=true

# TypeScript
openapi-generator-cli generate -i contracts/bk.openapi.yaml -g typescript-fetch -o q-os/bk-sdk/sdk/ts \
  --additional-properties=supportsES6=true,useSingleRequestParameter=true,withInterfaces=true

# Python
openapi-generator-cli generate -i contracts/bk.openapi.yaml -g python -o q-os/bk-sdk/sdk/py \
  --additional-properties=packageName=qos_bk_gen
Minimal UsageTypeScript (fetch-based)import { Configuration, DefaultApi } from './sdk/ts'; // adjust import path as needed

const cfg = new Configuration({ basePath: '[https://api.qos.goqik.com](https://api.qos.goqik.com)' });
const api = new DefaultApi(cfg);

(async () => {
  const res = await api.getCapabilities();
  console.log(res);
})();
Go// The Go SDK is generated under ./sdk/go. Import it using the module path configured in your repository.
Python# The package name for Python is qos_bk_gen (see ./sdk/py)
GovernanceAll SDK changes must originate from updating contracts/bk.openapi.yaml. Any manual edits to generated files will be overwritten by CI. Contract validation is enforced by Contract-Guard (Q-API 3.3 compliance).

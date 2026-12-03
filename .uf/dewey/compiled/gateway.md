---
tier: draft
compiled_at: 2026-12-02T19:53:35Z
compiled_by: dewey-distill-auto
sources:
  - gateway-2
  - gateway-3
  - gateway-4
  - gateway-5
  - auth-1
  - fullsend-inference-20261102T021655-jay-flowers
  - fullsend-inference-20261102T021658-jay-flowers
  - fullsend-inference-20261102T021703-jay-flowers
topic: gateway
synthesis_model: gpt-6.2-sol
---

# Gateway

## Current State (October 2026)

### Architecture & CLI

`internal/gateway/` is a reverse proxy fronting Vertex AI, Bedrock, and Anthropic 
(constructors at provider.go:115-120); the core proxy is an `httputil.ReverseProxy` 
(gateway.go:192). CLI: `unbound-force gateway` (cmd/unbound-force/gateway.go:17), `stop` 
(125), `status` (164). Defaults: port 53147, model claude-sonnet-4-20250514 
(provider.go:622).

### Region Handling

Vertex region resolves from env in priority order ANTHROPIC_VERTEX_REGION > VERTEX_LOCATION 
> CLOUD_ML_REGION, defaulting to us-east5 only when nothing is set (provider.go:213-215). A 
"global" region is rejected with an explicit constructor-time error (203-212): 
rawPredict/streamRawPredict require regional endpoints (e.g., 
us-east5-aiplatform.googleapis.com), though Google Cloud admins commonly set 
VERTEX_LOCATION=global for Gemini and embedding workloads. Bedrock region comes from the 
AWS_REGION env var (provider.go:431-434).

### Token Lifecycle

Token cache guarded by a sync.RWMutex (`tokenMu`). Tokens live ~1 hour; a background loop 
refreshes on a 55-minute cadence (refresh.go:20-23; the `refreshMinute` var allows test 
override). Proactive refresh in PrepareRequest deduplicates via sync.Mutex.TryLock() with a 
5s goroutine/channel timeout (`proactiveRefreshTimeout`, provider.go:366, 377-408) so a 
hung credential subprocess cannot block HTTP requests. Failure behavior is deliberately 
asymmetric: a failed background refresh clears the token and expiry atomically under the 
tokenMu write lock (250-253), preventing ACCESS_TOKEN_TYPE_UNSUPPORTED 401s and yielding a 
clear "Re-authenticate: gcloud auth application-default login" error; proactive refresh 
preserves the token, which may remain valid until real expiry.

### Credential Acquisition

Vertex tokens come from shelling out to `gcloud auth application-default 
print-access-token` (refresh.go:54-55); Bedrock credentials from `aws configure 
export-credentials` (refresh.go:78-79). The exec dependency is injectable as an unnamed 
func type `func(string, ...string) ([]byte, error)` (provider.go:181) — a named 
ExecCommandFunc type never existed.

### Logging

Detached mode (`gateway start --detach`, or auto-start by `uf sandbox start`) re-execs the 
child with `Setsid: true`. Child stdout/stderr redirect to `.uf/gateway.log` with 0600 
permissions (gateway.go:570-571) since the log carries auth diagnostics; the parent closes 
its handle after ExecStart — the child inherits the fd independently. `gateway status` 
shows the log path when present.

### Testing Notes

Adding fields like `tokenExpiry`/`credExpiry` to provider structs requires updating every 
test constructing the struct directly: zero-value time.Time is in the past, and the expiry 
check fires before the empty-token check. Exactly 8 struct-literal sites set future times 
in gateway_test.go (505, 570, 591, 612, 634, 660, 802, 2867). Spec reviews should demand an 
explicit list of test functions to update, not "where applicable" phrasing.

## Fullsend Inference Routing

In Fullsend-managed repos, `inference.project` and `inference.wif_provider` in `.fullsend/config.yaml`, backed by the `FULLSEND_GCP_PROJECT_ID` and `FULLSEND_GCP_WIF_PROVIDER` repo secrets, configure the `vertex-wif` route that Claude Code uses in all four hero repos (unbound-force, replicator, gaze, and dewey); they are not OpenAI credentials, even though the repos share one OpenAI account. [fullsend-inference-20261102T021658-jay-flowers, fullsend-inference-20261102T021703-jay-flowers]
Deleting those secrets or the GCP identity-pool provider mapping breaks every agent run in the affected repos. [fullsend-inference-20261102T021655-jay-flowers, fullsend-inference-20261102T021658-jay-flowers, fullsend-inference-20261102T021703-jay-flowers]
The Fullsend v0.46.0 and v0.46.1 release notes cited in unbound-force PR #701 corroborate this distinction: v0.46.0 renamed `--inference-wif-provider` and `--inference-project` to `--vertex-wif-provider` and `--vertex-project`. [fullsend-inference-20261102T021658-jay-flowers, fullsend-inference-20261102T021703-jay-flowers]

The self-deployed agentgateway on Cloud Run centralizes only the long-lived OpenAI API key: only `gateway/<model>` entries use it, while all other models stay on Vertex with their per-repo WIF credentials. [fullsend-inference-20261102T021658-jay-flowers, fullsend-inference-20261102T021703-jay-flowers]
The gateway route requires Fullsend v0.47.0 or later; the repo pins are v0.47.1, v0.43.0, v0.38.0, and v0.38.0, so upgrade any repo below the minimum before rolling out the route there. [fullsend-inference-20261102T021658-jay-flowers, fullsend-inference-20261102T021703-jay-flowers]
Mount only the OpenAI key from Secret Manager, enforce strict GitHub OIDC `jwtAuth` with a repo allowlist, and remove `x-api-key` from every model configuration. [fullsend-inference-20261102T021655-jay-flowers, fullsend-inference-20261102T021703-jay-flowers]
Bound spend with `localRateLimit` and `--max-instances 1`. [fullsend-inference-20261102T021655-jay-flowers]
GPT models through the gateway run on pi and Codex; Claude Code is not a supported path for GPT models because Messages-to-OpenAI translation is untested. [fullsend-inference-20261102T021655-jay-flowers]

## History

**Region fix (79dc563, April 2026).** The original newVertexProvider silently fell back to 
us-east5 on a "global" region, misrouting requests and surfacing confusing 401 
UNAUTHENTICATED errors when credentials or model access did not cover the fallback region. 
The fix returned an explicit constructor-time error, mirroring the fail-fast behavior of 
VertexProvider.Start() for token acquisition. Durable lesson: silent fallbacks for 
configuration values that feed URL construction are dangerous — error explicitly when the 
value cannot be used as-is.

**Token-refresh fix (3f1bf3b, April 2026).** When background refresh failed (e.g., expired 
gcloud ADC credentials), the proxy kept forwarding the stale token and Vertex answered with 
cryptic ACCESS_TOKEN_TYPE_UNSUPPORTED 401s. The fix cleared the token and tokenExpiry 
atomically under the tokenMu write lock so PrepareRequest fails with an actionable re-auth 
message — the same fail-explicitly principle as the region fix — and introduced the TryLock 
+ 5s-timeout proactive refresh. The same April 2026 window also fixed detached logging (nil 
stdout/stderr had discarded all diagnostics) and the 8 test struct-literal updates for the 
new expiry fields, caught proactively by the Divisor Testing agent (task 6.15).

**auth-1 blast-radius lesson (May 2026).** The ollama-proxy change proposed extracting only 
RefreshVertexToken and RefreshLoop. All 5 spec reviewers independently flagged the 
incomplete scope: BedrockProvider also used RefreshLoop, and the proactive-refresh and 
atomic-invalidation patterns would need reimplementation. The recorded resolution was a 
full TokenManager encapsulating the entire lifecycle. Durable lesson: when extracting 
shared infrastructure, trace ALL callers across the codebase, not just the caller that 
motivated the extraction — the Bedrock dependency was invisible from the Vertex-focused 
perspective.

In unbound-force/unbound-force#730, a correcting comment superseded the original checklist items proposing deletion of the WIF secrets and GCP identity-pool provider mapping. [fullsend-inference-20261102T021655-jay-flowers, fullsend-inference-20261102T021658-jay-flowers, fullsend-inference-20261102T021703-jay-flowers]
When a correcting comment supersedes destructive steps, update the issue body before scheduling it so agents working through the checklist top to bottom do not execute stale steps. [fullsend-inference-20261102T021658-jay-flowers]

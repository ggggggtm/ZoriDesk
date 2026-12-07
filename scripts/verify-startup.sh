#!/usr/bin/env bash
# Account-free startup/assembly and Provider failure regressions, not model E2E.
set -euo pipefail

race_args=()
case "${1:-}" in
  "") ;;
  --race) race_args=(-race); shift ;;
  *) echo "usage: bash scripts/verify-startup.sh [--race]" >&2; exit 2 ;;
esac
if [[ $# -ne 0 ]]; then
  echo "usage: bash scripts/verify-startup.sh [--race]" >&2
  exit 2
fi

repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
cd "$repo_root"
export GOTOOLCHAIN=local GOWORK=off GOFLAGS=-mod=readonly GOPROXY=off
go version

packages=(./internal/productidentity ./internal/settingsmigration ./cmd/loomd ./internal/app ./internal/api ./internal/runtime/piadapter ./internal/runtime/discoveryscan ./internal/provider)
# Keep formatting scoped to this slice; inherited unrelated files are not rewritten.
unformatted=$(gofmt -l \
  internal/productidentity/paths.go internal/productidentity/paths_test.go internal/productidentity/install_transaction_test.go internal/productidentity/uninstall_transaction_test.go \
  internal/settingsmigration/migration.go internal/settingsmigration/migration_test.go \
  cmd/loomd/product_identity_test.go cmd/loomd/main.go cmd/loomd/product_composition_work.go \
  cmd/loomd/local_app_service.go cmd/loomd/run.go cmd/loomd/run_test.go \
  cmd/loomd/product_daemon.go cmd/loomd/product_daemon_test.go \
  cmd/loomd/product_composition_agent_runtime.go cmd/loomd/optional_runtime_test.go \
  internal/app/runtime_daemon.go internal/app/optional_runtime_test.go \
  internal/api/local_product_read.go internal/api/optional_runtime_health_test.go \
  cmd/loomd/product_conversation_profiles_test.go \
  internal/provider/deepseek_conversation.go internal/provider/deepseek_conversation_test.go \
  internal/provider/anthropic_conversation.go internal/provider/anthropic_conversation_test.go \
  internal/runtime/piadapter/process_runner_test.go)
if [[ -n "$unformatted" ]]; then
  printf 'Unformatted files (not modified):\n%s\n' "$unformatted" >&2
  exit 1
fi
go mod verify
go build "${packages[@]}"
go vet "${packages[@]}"

# Fixed, reviewed fixture-only selection: no user accounts, installed tools, model
# servers or opt-in live gates. The checker rejects skipped or empty packages.
tests='^(TestSettingsMigration.*|TestInstallerTransaction.*|TestCOMP2C(Work|Core|ProductionBuilderDoesNotConstruct|Vault|LaterBundle|ProductionDoesNotConstructVault|LegacyCredential).*|TestZoriDesk.*|TestPaths.*|TestQ11.*|TestRun.*|TestDaemonBuildFailureNestedAmbiguityFailsClosed|TestExpandLocalAppServiceArgs.*|TestOptionalCredentialImportSourceFailsClosedOnUnsafePath|TestPrepareLocalAppInvocation.*|TestParseLocalAppServiceInvocation.*|TestMissionExecutionConfigFromDaemonBuild.*|TestLocalRuntimeObservationDaemon.*|TestNextRuntimeObservationSequence|TestPiLocalRuntimeProbeFactory.*|TestPiMetadataProcessRunnerSuccessIsolationAndCleanup|TestPiMetadataProcessRunnerMaterializesBoundLocalCatalog|TestDiscoverConfiguredRuntimes.*|TestProductSetupRemainsAvailableWhenNoRuntimeCanBuildATeam|TestProductDaemonColdStartAdmitsAllNativeProviderRuntimes|TestContainableProductObserverTimeoutRejectsMixedFailureChains|TestProductDaemonContainsExactPiMetadataTimeoutWithoutStoppingIPC|TestObserverFailureReasonIsClosedTypedAndNonDisclosing|TestOpenAICompatibleConversation.*|TestDeepSeekConversation.*|TestDeepSeekReasoning.*|TestMiniMaxConversation.*|TestAnthropicConversation.*|TestConversationProfileRouterExcludesCredentialEchoFromPersistedDiagnostics|TestConversationProfileRouterPreservesSafeProviderHTTPFailure|TestConversationProfileRouterShowsBrandedInvalidResponse|TestProductOperationalDiagnosticsUsesConversationAttemptTerminalFailure)$'
report=$(mktemp "${TMPDIR:-/tmp}/zoridesk-startup-tests.XXXXXX")
trap 'rm -f -- "$report"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
go test ${race_args[@]+"${race_args[@]}"} -json -run "$tests" -count=1 -timeout=180s "${packages[@]}" | tee "$report"
module=$(go list -m)
go run ./internal/testreport \
  "$module/internal/productidentity" \
  "$module/internal/settingsmigration" \
  "$module/cmd/loomd" "$module/internal/app" "$module/internal/api" \
  "$module/internal/runtime/piadapter" "$module/internal/runtime/discoveryscan" \
  "$module/internal/provider" < "$report"
echo "PASS: bounded startup/assembly and Provider failure regressions; not installed app or model E2E."

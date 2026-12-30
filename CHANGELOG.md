# k8s-debug-mode-operator Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]
### Added
- [#25] Support V3 dogus with their mapped values; dogus without support for it are skipped

### Changed
- [#25] Require `k8s-dogu-operator-crd` 3.8.0 or higher
- [#24] Update Go to 1.27.5
- [#24] Update Go dependencies, including the k8s libraries to v0.37.4 and `controller-runtime` to v0.25.3
- [#24] Update makefiles to 11.5.0, `ces-build-lib` to 6.3.0 and `golangci-lint` to v2.16.0
- [#24] Upgrade mockery to v3 and regenerate all mocks
- [#24] Use version 1.1.0 of `k8s-debug-mode-operator-crd` in the integration pipeline

### Removed
- [#24] Remove the dependency on `k8s-component-operator`
- [#24] Remove unused code and the unused Make target `helm-repo-config`
- [#24] Remove the Helm values `helmClientTimeoutMins`, `rollbackReleaseTimeoutMins` and `healthSyncIntervalMins` (`manager.env`), which had no effect

### Fixed
- [#24] Report an error when creating the Kubernetes client fails instead of ignoring it
- [#24] Apply the resource requests and limits from `values.yaml`; the deployment read them from different keys
- [#24] Write stage, log level and image pull policy to the correct Helm values in development builds
- [#25] A problem with a single dogu no longer blocks the debug mode for all others, and the original log levels are restored exactly as they were configured
- [#25] A completed debug mode can be activated again by setting a new `deactivateTimestamp`, without deleting the DebugMode-CR

## [v1.1.1] - 2026-12-21
### Security
- [#22] Update Go to 1.26.12 to fix CVE-2026-111943

## [v1.1.0] - 2026-09-15
### Added
- [#17] add german translation for usage.md
- [#20] store errormessage in condition

## [v1.0.3] - 2026-04-22
### Fixed
- [#15] do not reconcile completed debug mode-CRs

## [v1.0.2] - 2026-02-17
### Security
- [#13] Fix Golang stdlib CVE-2025-68121

## [v1.0.1] - 2025-12-16
### Removed
- [#10] Remove dogu restarts from debug-mode-operator
  - dogus will be restarted by the dogu-operator
### Changed
- [#9] Deleting the DebugMode-CR will deactivate the Debug-Mode itself

## [v1.0.0] - 2025-10-01
### Fixed
- [#7] image in component-patch-template

### Changed
- [#7] update component-dependency for k8s-debug-mode-operator-crd to >= v1.0.0

## [v0.3.0] - 2025-08-29
### Removed
- Removed component log level handling
  - debug-mode should not touch components

## [v0.2.0] - 2025-08-14
### Added
- Debug-Mode Operator Initial Implementation finished
  - changes all dogu and component log levels in a cluster to debug
  - reverts the log level to its original, after the deactivation timestamp has passed
- Documentation added on Location of CR Lib, how the reconciliation loop works and the state handled

## [v0.1.0] - 2025-08-06
### Added
- Initialize debug-mode-operator
    - scaffolding and initial operator code
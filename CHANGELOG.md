# k8s-debug-mode-operator Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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
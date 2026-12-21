# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project's packages adheres to [Semantic Versioning](http://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- Update architect to v10.21.0 and move the ATS tests from `pipenv` to `uv` (`tests/ats/pyproject.toml` and `uv.lock`), as app-test-suite 1.x needs them. The tests no longer wait for an App CR, as app-test-suite 1.x installs the chart as a plain Helm release.

## [3.2.4] - 2026-10-20

### Changed

- The release workflows authenticate as the `giantswarm-release` GitHub App instead of the taylorbot user, regenerated with devctl v8.148.1 ([giantswarm/giantswarm#2280](https://github.com/giantswarm/giantswarm/issues/2280)).

## [3.2.3] - 2026-09-29

### Fixed

- The `helm.sh/chart` label is valid for long chart versions: the 63-character cut trims the whole trailing run of `-`, `.` and `_`.
- Drop the version badges from the chart README so a release PR's `Chart.yaml` version bump no longer leaves `README.md` stale and fails the helm-docs pre-commit hook.

## [3.2.2] - 2026-09-04

### Fixed

- Update values schema to allow for injection of platform values

## [3.2.1] - 2026-09-04

### Fixed

- Derive the arm64 taint toleration from the effective `kubernetes.io/arch` node selector rather than from `architecture` alone. Pinning to arm64 with `nodeSelector: {kubernetes.io/arch: arm64}` and an empty `architecture` passed schema validation and rendered the selector with no toleration, so the pod stayed Pending forever against a tainted arm64 node pool with no render error. Either route is now safe.
- Skip the generated toleration only when an existing one actually covers the arm64 taint. The previous `uniq` collapsed just a field-for-field identical entry, so an equivalent toleration written with `operator: Exists`, or with `operator` omitted since `Equal` is the API default, produced a duplicate. Coverage is now decided by `key`, `effect`, `operator` and `value`, so a `kubernetes.io/arch=amd64` toleration no longer counts as covering arm64.

## [3.2.0] - 2026-09-03

### Added

- Add `architecture` value (`""` | `amd64` | `arm64`) to pin the workload to a CPU architecture. Setting `arm64` renders both the `kubernetes.io/arch` node selector and the toleration for the `kubernetes.io/arch=arm64:NoSchedule` taint that Giant Swarm arm64 node pools carry -- both are required, and setting only one fails in a different, non-obvious way, so a single value drives both. Defaults to `""`, which renders nothing, so output is unchanged for existing users. The scheduling logic lives in the `hello-world.podScheduling` helper and merges with the explicit `nodeSelector`/`tolerations` values.

### Fixed

- Allow keys in `nodeSelector`, which the generated schema rejected via `additionalProperties: false` -- any entry failed with "additional properties '<key>' not allowed". Same class of bug as the `affinity`/`podSecurityContext` fix in 3.0.4.

## [3.1.0] - 2026-07-30

### Added

- Add `crash` values to opt into staged failure injection for demos and testing: `crash.enabled` turns on a deliberate memory leak that drives a repeating OOMKill, with `crash.rateBytesPerSec` and `crash.gracePeriod` for tuning. Disabled by default.
- Add `extraEnv` value to inject additional environment variables into the container. Defaults to `[]`, so rendered output is unchanged for existing users.

### Changed

- Update the `helloworld` image to `0.7.0` (and align `appVersion`), which ships the memory-leak support that `crash.enabled` drives.

## [3.0.4] - 2026-07-22

### Fixed

- Allow full `affinity` and `podSecurityContext` values by setting `additionalProperties: true` on their `$ref`-based schema entries, which were previously rejecting all keys (e.g. `affinity.podAntiAffinity`).

## [3.0.3] - 2026-07-15

### Added

- Artifact Hub metadata in `Chart.yaml`: `maintainers`, `artifacthub.io/license` and `artifacthub.io/links` annotations. ([roadmap#3940](https://github.com/giantswarm/roadmap/issues/3940))

## [3.0.2] - 2026-03-31

### Fixed

- Specify `additionalProperties` for all annotation configuration options

## [3.0.1] - 2026-03-30

### Changed

- Include all JSON schema for validating values in chart, by setting `bundle: true` in `.schema.yaml`

### Removed

- Remove config value `.podDisruptionBudget.enabled` as it's not compliant with K8s PodDisruption spec schema.

## [3.0.0] - 2026-03-25

### Changed

- Update Helm chart values schema with `additionalProperties: false` on the root level.

## [2.11.0] - 2025-12-17

### Changed

- Chart: Replace `gateway.*` values with `route.*` for full Gateway API compliance.
  - Support multiple route kinds: `HTTPRoute`, `GRPCRoute`, `TCPRoute`, `TLSRoute`, `UDPRoute`.
  - Add `hostnames`, `parentRefs`, `matches`, `filters`, and `additionalRules` configuration.
  - Add Envoy Gateway `SecurityPolicy` support with `basicAuth`, `cors`, `jwt`, `oidc`, `extAuth`, and `authorization`.
  - Support templating in `hostnames` and `additionalRules`.
  - Update `values.schema.json` with route configuration schema.

## [2.10.0] - 2025-12-09

### Added

- Chart: add annotations `io.giantswarm.application.audience` and `io.giantswarm.application.managed` to metadata.

### Changed

- Chart: change annotation `application.giantswarm.io/team` to the OCI-compliant form `io.giantswarm.application.team`.
- Chart: update `sources` list.
- Chart: update `keywords` list.

### Removed

- Chart: Remvove `maintainers` key.
- Template helpers: Remove `giantswarm.io/service-type: managed` annotation.

## [2.9.1] - 2025-07-22

### Added

- Chart: Add missing newline at EOF.

### Changed

- Chart: Update metadata.

## [2.9.0] - 2025-07-18

### Added

- Add a secret key as env var.

## [2.8.1] - 2025-03-18

### Changed

- Chart: Update README.md.

## [2.8.0] - 2025-03-14

### Changed

- Add HTTP->HTTPS redirect in the HTTPRoute CR.

## [2.7.0] - 2025-02-27

### Added

- Chart: Add support for cross-namespace Gateway API references. ([#180](https://github.com/giantswarm/hello-world-app/pull/180))

## [2.6.1] - 2024-12-25

### Added

- Chart: Some chores. ([#172](https://github.com/giantswarm/hello-world-app/pull/172))
  - Chart: Add Gateway API docs.

### Changed

- Chart: Some chores. ([#172](https://github.com/giantswarm/hello-world-app/pull/172))
  - Chart: Update `README.md`.
  - Chart: Reorder `parentRefs`.
  - Values: Uncomment `gateway.annotations`.

## [2.6.0] - 2024-12-20

### Added

- Add support for Gateway API, a new `HTTPRoute` resource, as an optional deployment.

## [2.5.0] - 2024-11-13

### Added

- Repository: Some chores. ([#166](https://github.com/giantswarm/hello-world-app/pull/166))
  - Deployment: Make probes configurable.
  - Values: Add docs.

### Changed

- Repository: Some chores. ([#166](https://github.com/giantswarm/hello-world-app/pull/166))
  - CircleCI: Rework `config.yml`.
  - PDB: Reorder selector.
  - ServiceMonitor: Reorder and use correct labels.
  - Chart: Update `README.md`.

### Removed

- Repository: Some chores. ([#166](https://github.com/giantswarm/hello-world-app/pull/166))
  - Ingress: Remove compatibility checks.
  - Values: Remove `global.podSecurityStandards.enforced`.

## [2.4.0] - 2024-09-23

### Added

- Add option to create `ServiceMonitor` object for monitoring

## [2.3.2] - 2024-06-11

### Changed

- Update App version to `0.2.1`.

## [2.3.1] - 2024-01-29

### Fixed

- Move pss values under the global property

## [2.3.0] - 2023-11-23

## [2.2.0] - 2023-11-02

### Added

- Values: Add `podLabels`. ((#124)[https://github.com/giantswarm/hello-world-app/pull/124])
- Values: Add `serviceAccount.automount`. ((#124)[https://github.com/giantswarm/hello-world-app/pull/124])
- Values: Add `volumes` & `volumeMounts`. ((#124)[https://github.com/giantswarm/hello-world-app/pull/124])

## [2.1.0] - 2023-10-16

### Added

- Values: Add `global.podSecurityStandards.enforced`. ((#118)[https://github.com/giantswarm/hello-world-app/pull/118])

### Changed

- Values: Tighten `securityContext`. ((#118)[https://github.com/giantswarm/hello-world-app/pull/118])
- Values: Make `topologySpreadConstraints` an array. ((#118)[https://github.com/giantswarm/hello-world-app/pull/118])

## [2.0.0] - 2023-04-20

- Chart: Rename to  `hello-world`.

## [1.3.5] - 2023-04-20

- Deployment: Improve `topologySpreadConstraints`.

## [1.3.4] - 2023-04-20

- Chart: Always enable `NetworkPolicy`.

## [1.3.3] - 2023-04-19

### Added

- Chart: Install `NetworkPolicyy` when ingress is enabled and Cilium is present on the cluster.

## [1.3.2] - 2023-04-19

### Changed

- Chart: Minor improvements.

## [1.3.1] - 2023-04-18

### Added

- PSP: Add `projected` volume.

## [1.3.0] - 2023-03-09

### Added

- Chart: Add PSP with `runtime/default` seccomp profile.

## [1.2.2] - 2022-10-20

## [1.2.1] - 2022-10-20

- Values: Improve defaults.
- Deployment: Use common labels for pods.

## [1.2.0] - 2022-10-12

- Service: Add support for labels & annotations.

## [1.1.1] - 2022-09-13

- Image: Make registry configurable.

## [1.1.0] - 2022-09-06

- HPA: Use `autoscaling/v2`.

## [1.0.1] - 2022-08-25

- Values: Increase default limits.

## [1.0.0] - 2022-08-15

- Major rework: Upgrading from previous version might not work. Rather remove older versions and do a fresh install.

## [0.3.0] - 2022-03-14

- `Chart.yaml` includes now more metadata info, including explicitely set `appVersion`
- `_templates.yaml` is introduced and supports team label handling

## [0.2.0] - 2022-01-19

## Added

- Add `ingressClassName` value to allow users to specify different ingressClassName on the Ingress resource.

## [0.1.1] - 2022-01-07

## Fixed

- Update chart metadata to align with QA checks.

## [0.1.0] - 2021-09-08

First release published to the Giant Swarm catalog

## Changed

- Remove container image + CI configuration for building container image
- Add Ingress

## [0.0.1] 2020-07-16

Initial release

[Unreleased]: https://github.com/giantswarm/hello-world-app/compare/v3.2.4...HEAD
[3.2.4]: https://github.com/giantswarm/hello-world-app/compare/v3.2.3...v3.2.4
[3.2.3]: https://github.com/giantswarm/hello-world-app/compare/v3.2.2...v3.2.3
[3.2.2]: https://github.com/giantswarm/hello-world-app/compare/v3.2.1...v3.2.2
[3.2.1]: https://github.com/giantswarm/hello-world-app/compare/v3.2.0...v3.2.1
[3.2.0]: https://github.com/giantswarm/hello-world-app/compare/v3.1.0...v3.2.0
[3.1.0]: https://github.com/giantswarm/hello-world-app/compare/v3.0.4...v3.1.0
[3.0.4]: https://github.com/giantswarm/hello-world-app/compare/v3.0.3...v3.0.4
[3.0.3]: https://github.com/giantswarm/hello-world-app/compare/v3.0.2...v3.0.3
[3.0.2]: https://github.com/giantswarm/hello-world-app/compare/v3.0.1...v3.0.2
[3.0.1]: https://github.com/giantswarm/hello-world-app/compare/v3.0.0...v3.0.1
[3.0.0]: https://github.com/giantswarm/hello-world-app/compare/v2.11.0...v3.0.0
[2.11.0]: https://github.com/giantswarm/hello-world-app/compare/v2.10.0...v2.11.0
[2.10.0]: https://github.com/giantswarm/hello-world-app/compare/v2.9.1...v2.10.0
[2.9.1]: https://github.com/giantswarm/hello-world-app/compare/v2.9.0...v2.9.1
[2.9.0]: https://github.com/giantswarm/hello-world-app/compare/v2.8.1...v2.9.0
[2.8.1]: https://github.com/giantswarm/hello-world-app/compare/v2.8.0...v2.8.1
[2.8.0]: https://github.com/giantswarm/hello-world-app/compare/v2.7.0...v2.8.0
[2.7.0]: https://github.com/giantswarm/hello-world-app/compare/v2.6.1...v2.7.0
[2.6.1]: https://github.com/giantswarm/hello-world-app/compare/v2.6.0...v2.6.1
[2.6.0]: https://github.com/giantswarm/hello-world-app/compare/v2.5.0...v2.6.0
[2.5.0]: https://github.com/giantswarm/hello-world-app/compare/v2.4.0...v2.5.0
[2.4.0]: https://github.com/giantswarm/hello-world-app/compare/v2.3.2...v2.4.0
[2.3.2]: https://github.com/giantswarm/hello-world-app/compare/v2.3.1...v2.3.2
[2.3.1]: https://github.com/giantswarm/hello-world-app/compare/v2.3.0...v2.3.1
[2.3.0]: https://github.com/giantswarm/hello-world-app/compare/v2.2.0...v2.3.0
[2.2.0]: https://github.com/giantswarm/hello-world-app/compare/v2.1.0...v2.2.0
[2.1.0]: https://github.com/giantswarm/hello-world-app/compare/v2.0.0...v2.1.0
[2.0.0]: https://github.com/giantswarm/hello-world-app/compare/v1.3.5...v2.0.0
[1.3.5]: https://github.com/giantswarm/hello-world-app/compare/v1.3.4...v1.3.5
[1.3.4]: https://github.com/giantswarm/hello-world-app/compare/v1.3.3...v1.3.4
[1.3.3]: https://github.com/giantswarm/hello-world-app/compare/v1.3.2...v1.3.3
[1.3.2]: https://github.com/giantswarm/hello-world-app/compare/v1.3.1...v1.3.2
[1.3.1]: https://github.com/giantswarm/hello-world-app/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/giantswarm/hello-world-app/compare/v1.2.2...v1.3.0
[1.2.2]: https://github.com/giantswarm/hello-world-app/compare/v1.2.1...v1.2.2
[1.2.1]: https://github.com/giantswarm/hello-world-app/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/giantswarm/hello-world-app/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/giantswarm/hello-world-app/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/giantswarm/hello-world-app/compare/v1.0.1...v1.1.0
[1.0.1]: https://github.com/giantswarm/hello-world-app/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/giantswarm/hello-world-app/compare/v0.3.0...v1.0.0
[0.3.0]: https://github.com/giantswarm/hello-world-app/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/giantswarm/hello-world-app/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/giantswarm/hello-world-app/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/giantswarm/hello-world-app/compare/v0.0.1...v0.1.0
[0.0.1]: https://github.com/giantswarm/hello-world-app/releases/tag/v0.0.1

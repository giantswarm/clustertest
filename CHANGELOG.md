# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [5.6.8] - 2026-12-10

### Fixed

- `AreNoPodsCrashLoopingWithFilter`: Apply all label filters. Each one replaced the previous, so only the last was applied.

## [5.6.7] - 2026-11-17

### Changed

- Go: Update dependencies.

## [5.6.6] - 2026-11-02

### Changed

- Go: Update dependencies.

## [5.6.5] - 2026-10-25

### Changed

- Go: Update dependencies.

## [5.6.4] - 2026-10-20

### Changed

- Go: Update dependencies.
- Go: Update to v1.27.2.
- CI: Use the `architect` orb's commands instead of custom tool installation steps.

## [5.6.3] - 2026-10-12

### Changed

- Go: Update dependencies.

## [5.6.2] - 2026-10-01

### Changed

- Go: Update dependencies.

## [5.6.1] - 2026-10-01

### Changed

- Bumped `gitsemver` from `v2.0.1` to `v3.0.1`, which moves the import path to
  `github.com/giantswarm/gitsemver/v3`. `WithVersion` now also routes the gitsemver v3 dev-build schema
  `X.Y.Z-r<branch-hash>t<timestamp>h<sha>` to the `-test` catalog. Before this, a chart built from a branch
  by a toolchain on gitsemver v3 was looked up in the stable catalog and never found. The superseded
  `X.Y.Z-dev.<branch>.<date>.<time>` schema is still recognised.
- Go: Update dependencies.

## [5.6.0] - 2026-09-16

### Added

- Register `source.toolkit.fluxcd.io/v1` in the client scheme, alongside the existing `v1beta2`. `OCIRepository` and `HelmRepository` graduated to `v1`, and that is the version Giant Swarm cluster and app bundle charts emit, so consumers had to call `AddToScheme` themselves to work with those types.
- `helmrelease.IsHelmReleaseVersion` and `helmrelease.HasDeployedVersion` assert the chart version a HelmRelease has actually deployed, based on `status.history` rather than the version Flux last attempted.
- `helmrelease.EnsureSource` and `helmrelease.DeleteSource` manage either an `OCIRepository` or a `HelmRepository`, with a chart version pinned by tag. `helmrelease.UpdateOCIRepositoryTag` moves an existing source to another version, which is how an upgrade is triggered for a HelmRelease pulling through `spec.chartRef`.

### Changed

- `helmrelease.IsHelmReleaseReady` no longer errors when the HelmRelease doesn't exist yet, so it can be used to wait for one that is still being created.
- Deprecate `helmrelease.EnsureOCIRepository` and `helmrelease.DeleteOCIRepository` in favour of `helmrelease.EnsureSource` and `helmrelease.DeleteSource`. They keep working unchanged.

## [5.5.5] - 2026-09-02

### Changed

- Go: Update dependencies.

## [5.5.4] - 2026-09-02

### Changed

- Go: Update dependencies.

## [5.5.3] - 2026-08-22

### Changed

- Go: Update dependencies.

## [5.5.2] - 2026-08-21

### Changed

- Go: Update dependencies.

## [5.5.1] - 2026-07-26

### Changed

- Go: Update dependencies.

## [5.5.0] - 2026-07-25

### Added

- Application: Add support for the AKS provider (`ProviderAKS`), including detection of the `cluster-aks` cluster app.
- Client: Tune QPS/Burst (defaults 50/100, overridable via `E2E_CLIENT_QPS` / `E2E_CLIENT_BURST`) to avoid silent client-side throttling during E2E suites that repeatedly list whole-cluster resources.
- Client: Install a retrying transport that retries idempotent (GET/HEAD) requests on transient failures (network errors and HTTP 429/500/502/503/504) with bounded exponential backoff, honoring the server's `Retry-After` header and the request context deadline.

## [5.4.0] - 2026-06-15

### Changed

- Application: When building an ephemeral Release from the latest published release, only override the cluster app version when it was explicitly requested (non-empty cluster app version or an `E2E_OVERRIDE_VERSIONS` entry for the cluster app). Otherwise the release's pinned cluster app version is kept, so suites that only test an app no longer incidentally bump the provider cluster chart to its latest version.

## [5.3.1] - 2026-06-10

### Changed

- fix(deps): update module golang.org/x/text to v0.38.0 (#723)
- fix(deps): update module github.com/giantswarm/gitsemver/v2 to v2.0.1 (#722)
- fix(deps): update module github.com/mittwald/go-helm-client to v0.13.1 (#721)
- fix(deps): update module github.com/fluxcd/pkg/apis/meta to v1.29.0 (#720)

## [5.3.0] - 2026-06-03

### Changed

- Application: Detect dev builds using `giantswarm/gitsemver` `IsValidDev` in addition to the existing SHA-suffix pattern, so that the `<VERSION>-dev.<branch>.<date>.<time>` format also triggers the `-test` catalog override.

## [5.2.0] - 2026-05-29

### Added

- Failure Handler: Add `CertificatesNotReady` to collect debug info for non-ready cert-manager Certificates, CertificateRequests, Orders, and Challenges.
- Failure Handler: Add `ExternalDNSIssues` to collect status and logs from external-dns Deployments in the workload cluster.

## [5.1.0] - 2026-05-22

### Added

- HelmRelease: Add service account name support.

### Fixed

- HelmRelease: Disable `createNamespace` when running in-cluster.

### Changed

- Go: Update dependencies.

## [5.0.1] - 2026-05-08

### Changed

- Go: Update dependencies.

## [5.0.0] - 2026-05-05

### Removed

- Failure Handler: Remove LLM.

## [4.3.1] - 2026-05-04

### Changed

- Go: Update dependencies.

## [4.3.0] - 2026-05-04

### Fixed

- Add `architect` context to the `tests` job so nancy authenticates against Sonatype OSS Index and avoids anonymous rate limits.

## [4.2.0] - 2026-04-15

### Added

- Add Gateway API (`HTTPRoute`, `Gateway`) types to the client scheme.

## [4.1.0] - 2026-04-14

### Added

- Add support for Proxmox.

## [4.0.1] - 2026-03-26

### Fixed

- Parse catalog suffix from `E2E_OVERRIDE_VERSIONS` values (e.g. `app=1.0.0:catalog`) to avoid invalid semver errors.
- Bump `releases/sdk` to v0.12.0 to preserve `dependsOn` when overriding release apps.

## [4.0.0] - 2026-03-18

### Changed

- Bump `sigs.k8s.io/cluster-api` from v1.10.10 to v1.12.3 and migrate from `v1beta1` to `v1beta2` API types.
- `MachinePool` is now part of core API (`api/core/v1beta2`) instead of experimental (`exp/api/v1beta1`).
- Condition check functions now use `metav1.ConditionStatus` (instead of `corev1.ConditionStatus`) and `string` (instead of `capi.ConditionType`).
- Fix `checkCondition` to treat empty `expectedReason` as "match any reason" instead of requiring an exact empty string match.

## [3.3.0] - 2026-03-04

### Added

- Add new functions `IsControlPlaneConditionSet` and `GetControlPlaneResource` to check conditions for control plane resources (besides KubeadmControlPlane).

## [3.2.0] - 2026-02-27

### Added

- Add `first_previous_major` magic value for `E2E_RELEASE_PRE_UPGRADE` to resolve the earliest non-deprecated release from the previous major version.

## [3.1.3] - 2026-02-17

### Changed

- Go: Update dependencies.
- Client: Some improvements. ([#619](https://github.com/giantswarm/clustertest/pull/619))
  - Conditions: Rework `IsClusterReadyCondition`.
  - Client: Rework `NewFromSecret`.
  - Client: Rework `GetClusterKubeConfig`.
  - Client: Rework `getTeleportKubeConfig`.
  - Client: Rework `getCAPIKubeConfig`.

## [3.1.2] - 2026-02-03

### Changed

- New parameter specifying agent for the E2E failure investigation.

### Fixed

- Fix LLM investigation service endpoint URL to include namespace for cross-namespace DNS resolution.

## [3.1.1] - 2026-01-16

### Fixed

- Fix `GetLatestAppVersion` to return the semantically highest version instead of the most recently created GitHub release.
  This prevents backport releases (e.g., `v5.4.0`) from being incorrectly selected over newer versions (e.g., `v6.4.x`).

## [3.1.0] - 2026-01-08

### Changed

- **BREAKING**: Removed deprecated second parameter from `WithAppVersions()`. New signature: `WithAppVersions(clusterVersion string)`.
- **BREAKING**: Removed deprecated second parameter from `WithAppValues()`. New signature: `WithAppValues(clusterValues string, templateValues *TemplateValues)`.
- **BREAKING**: Removed deprecated second parameter from `WithAppValuesFile()`. New signature: `WithAppValuesFile(clusterValuesFile string, templateValues *TemplateValues)`.

### Removed

- Removed deprecated `UsesUnifiedClusterApp()` function (always returned true).
- Removed deprecated `IsUnifiedClusterAppWithDefaultApps()` function (always returned true).

## [3.0.0] - 2026-01-08

### Changed

- **BREAKING**: All providers now always use Releases. Removed `IsProviderSupported` check from `GetRelease()`.
- **BREAKING**: Removed `DefaultAppsApp` field from `Cluster` struct. All providers use unified cluster apps.
- **BREAKING**: Removed `DefaultApps` field from `BuiltCluster` struct.
- **BREAKING**: Removed `ProviderGCP` and `ProviderOpenStack` providers (unused, not supported by Releases).
- Simplified `IsUnifiedClusterAppWithDefaultApps()` to always return `true` (deprecated).
- Simplified `UsesUnifiedClusterApp()` to always return `true` (deprecated).
- Updated `WithAppVersions()`, `WithAppValues()`, `WithAppValuesFile()` - second parameter (defaultApps) is now ignored and deprecated.
- Simplified `Build()` function to only build cluster app and release.
- Simplified `LoadCluster()` to not attempt loading default-apps.
- Simplified `ApplyBuiltCluster()` to not deploy default-apps.

## [2.2.2] - 2025-12-15

### Changed

- Go: Update dependencies.

## [2.2.1] - 2025-11-27

### Changed

- Go: Update dependencies.

## [2.2.0] - 2025-11-25

### Changed

- Add new failureHandler to prompt an LLM about the test failures.

## [2.1.2] - 2025-10-22

### Changed

- Go: Update dependencies.

## [2.1.1] - 2025-10-16

### Changed

- Bump Releases SDK to v0.11.0 to include support for EKS.

## [2.1.0] - 2025-10-16

### Added

- Add support for EKS provider.

## [2.0.3] - 2025-10-09

### Changed

- Failure Handler: Also use Helm API v2.

## [2.0.2] - 2025-10-09

### Changed

- Go: Update dependencies.

## [2.0.1] - 2025-10-09

### Changed

- Go: Update dependencies.

## [2.0.0] - 2025-10-08

### Changed

- Use api version `v2` when querying Helm custom resources.

## [1.41.0] - 2025-09-25

### Added

- Add new `failureHandler` to show useful information about `HelmReleases` that are not ready.

## [1.40.0] - 2025-08-29

### Fixed

- Correctly auto-detect the previous release to use for upgrade tests.

## [1.39.3] - 2025-08-28

### Changed

- Go: Update dependencies.

## [1.39.2] - 2025-08-23

### Changed

- Go: Downgrade Cluster API to v1.10.5.

## [1.39.1] - 2025-08-22

- Go: Update dependencies.

## [1.39.0] - 2025-08-19

### Added

- Skip previous major upgrade testing when releasing the first version of a new major (e.g., skip v29→v30 testing when v30.0.0 is the first v30.x release).

### Changed

- Go: Update dependencies.

## [1.38.2] - 2025-08-06

### Changed

- Improve cluster creation error logging.

## [1.38.1] - 2025-07-30

### Changed

- Go: Update dependencies.

## [1.38.0] - 2025-07-30

### Changed

- Conditions: Make `IsClusterReadyCondition` return the client. ([#490](https://github.com/giantswarm/clustertest/pull/490))

## [1.37.0] - 2025-07-15

### Added

- Adds support for the value "previous_major" to the `E2E_RELEASE_PRE_UPGRADE` environment variable.

## [1.36.0] - 2025-07-10

### Added

- Backoff retry logic for `GetLatestAppVersion()` to handle transient GitHub API failures
- Automate the process of setting up E2E upgrade tests

## [1.35.0] - 2025-06-26

### Added

- Add helmrelease api version `v2beta2`.
- Introduced a new `AreNoPodsCrashLoopingWithFilter` function that can check for pod restart counts using a filter to select pods based on labels.

## [1.34.0] - 2025-06-12

### Added

- Introduced new slice-based WaitConditions that can returns a slice of items to be used in comparisons

### Fixed

- Fix linting issues.

## [1.33.0] - 2025-02-20

### Changed

- Handle `E2E_WC_KEEP` env var in framework when deleting a cluster

## [1.32.1] - 2025-01-09

### Fixed

- Correctly handle a context with a deadline within `Wait.For` calls.

## [1.32.0] - 2025-01-06

### Fixed

- Improved error message when KubeConfig data not populated

### Added

- Added `AreNoPodsCrashLooping` wait function to check for pods with containers restarting too much

## [1.31.0] - 2024-11-28

### Added

- Added a `Bundle` function to allow using multiple FailureHandlers together

## [1.30.2] - 2024-11-07

### Fixed

- Fix override the release name with a unique suffix to avoid conflicts for provider with a hyphen.

## [1.30.1] - 2024-11-07

### Fixed

- Releases SDK for Cloud Director

## [1.30.0] - 2024-11-07

### Changed

- Updated releases SDK to include Cloud Director

## [1.29.0] - 2024-10-21

### Added

- Add support for the unified cluster-cloud-director app. As of cluster-cloud-director v0.62.0, default apps are deployed by cluster-cloud-director

## [1.28.0] - 2024-10-15

### Changed

- Updated releases SDK to include support for VSphere and Cloud Director

## [1.27.3] - 2024-10-08

### Fixed

- Enusre the cluster Provider value is populated when loading an existing workload cluster

## [1.27.2] - 2024-10-03

### Fixed

- Correctly handle pointer in log output
- Clean up some debug log output and continue loop on error

## [1.27.1] - 2024-10-03

### Fixed

- Also include container status in pod debugging output

## [1.27.0] - 2024-10-03

### Added

- Added new failurehandler for non-ready Pods

### Changed

- Also get Pod events when debugging pods from a failurehandler

## [1.26.1] - 2024-10-01

### Fixed

- Updated GetLogs to support pods with multiple containers.
- Exclude currently running jobs when looking for Jobs that haven't succeeded

## [1.26.0] - 2024-10-01

### Changed

- If attempting to get a WC client that isn't found but matches the name of the MC we'll return the MC Kube client. This helps reuse existing framework functions for testing of MCs without a lot of breaking changes to functions.

### Added

- Added a new `JobsUnsuccessful` failure handler to attempt to get more information about why a cluster has failing Jobs.

## [1.25.0] - 2024-09-23

### Added

- Added several cluster-wide WaitConditions for Deployments, DaemonSets, StatefulSets, Jobs and Pods being in an expected state.

### Fixed

- Fallback to the default context in the Kubeconfig if empty context name provided

## [1.24.1] - 2024-09-19

### Fixed

- Correctly get the latest release of an App from GitHub API

## [1.24.0] - 2024-09-16

### Changed

- Updated Go version to v1.23.1

## [1.23.0] - 2024-09-06

### Changed

- Update module sigs.k8s.io/cluster-api to v1.8.2

## [1.22.0] - 2024-09-05

### Added

- Add support for Flux HelmRelease v2beta1 API.

## [1.21.1] - 2024-09-02

### Fixed

- Remove prefix from App version override for Releases.

## [1.21.0] - 2024-08-30

### Changed

- Updated the default base labels to cover more CICD provided env vars

## [1.20.0] - 2024-08-27

### Added

- Add support for unified cluster-vsphere app. With cluster-vsphere v0.61.0 and newer, default apps are deployed with cluster-vsphere, and default-apps-vsphere app is not deployed anymore.

## [1.19.0] - 2024-08-19

### Added

- Added allowing access to private E2E WC using kubeconfig generated by Teleport.

## [1.18.0] - 2024-08-15

### Changed

- Updated all modules to latest (including support for Kubernetes v1.31)

## [1.17.1] - 2024-08-08

### Fixed

- Ensure release version is correctly removing the prefix if found

## [1.17.0] - 2024-08-06

### Changed

- Changed `IsClusterReadyCondition` to no longer return an error when failed to lookup kubeconfig secret due to possibly transient network errors, instead returns `false, nil` with logging of the error so a retry can be performed. Now also checks if `ctx` has timed out.

## [1.16.2] - 2024-07-26

### Fixed

- Bump releases SDK to correctly get latest release

## [1.16.1] - 2024-07-23

### Fixed

- Bump releases SDK to actually handle Azure

## [1.16.0] - 2024-07-23

### Changed

- Bump releases SDK to 0.5.0 with CAPZ support

## [1.15.0] - 2024-07-19

### Fixed

- Fixed `isShaVersion` regex to also allow for versions with pre-release suffix already (e.g. `-gs3`)

### Changed

- Replaced `getLatestReleaseVersion` with `GetLatestAppVersion`
- Log output of release name now handled in `Build` instead of `GetRelease`

### Added

- Added `IsDefaultApp` to Cluster to allow checking if a given App is a default app installed for that cluster
- Added `WithAppOverride` to Cluster to allow overriding default apps included on a Release (note: only supports providers that have moved to Releases already)

## [1.14.0] - 2024-07-08

### Added

- Also print out the last 5 lines of logs when debugging pods

## [1.13.0] - 2024-07-08

### Breaking Changed

- The `failurehandler.AppIssues` function no longer takes in a context and instead creates its own to ensure it isn't passed in an already timed-out context

### Added

- New failurehandler functions: `DeploymentsNotReady`, `DaemonSetsNotReady` & `StatefulSetsNotReady`
- Added `GetPodsForStatefulSet` and `GetPodsForDaemonSet` to client

## [1.12.0] - 2024-07-05

### Added

- Moved `ShouldSkipUpgrade` from cluster-test-suites so it can be reused by cluster-standup-teardown also.

## [1.11.1] - 2024-07-04

### Fixed

- HTTP Client must use its own dialer to be able to access the `addr` var

## [1.11.0] - 2024-07-04

### Added

- Added new DNS resolver client
- Added new HTTP Client

## [1.10.1] - 2024-07-04

### Fixed

- Added `E2E_WC_KEEP` environment variable constant

## [1.10.0] - 2024-07-01

### Changed

- Refactored Release handling to support upgrade logic similar to `E2E_OVERRIDE_VERSIONS`

## [1.9.0] - 2024-06-28

### Added

- Added a helper function to get the logs from a given Pod
- Added a helper function to get all pods for a given Deployment
- Added new `failurehandlers` package to provide extra debugging when Gomega assertions fail - includes the first helper `AppIssues` to be used to debug why Apps might not be installed correctly

## [1.8.0] - 2024-06-27

### Added

- Added helper functions for getting Events related to a given Kubernetes resource

## [1.7.0] - 2024-06-27

### Added

- Support the `E2E_RELEASE_VERSION` and `E2E_RELEASE_COMMIT` environment variables to control what base Release to use

### Changed

- Refactored all supported environment variables into their own module

## [1.6.0] - 2024-06-25

### Changed

- Updated all dependencies (including transient) to latest versions
- Added replace directive for `mergo` (see note: https://github.com/darccio/mergo#100)

## [1.5.0] - 2024-06-25

### Added

- Added the Cert-Manager types schema to the Kubernetes client

## [1.4.0] - 2024-06-24

### Changed

- Updated all dependencies to latest versions
- Changed `NewDynamicRESTMapper` to use http client

## [1.3.1] - 2024-06-20

### Added

- Extra logging when `checkNodesReady` fails condition check that shows the current node taints.

## [1.3.0] - 2024-06-20

### Added

- Add support for unified cluster-azure app. With cluster-azure v0.14.0 and newer, default apps are deployed with cluster-azure nd default-apps-azure app is not deployed anymore.

## [1.2.0] - 2024-06-19

## [1.1.0] - 2024-06-13

### Fixed

- Switched to using `sigs.k8s.io/yaml` for yaml parsing.

### Added

- Added a new `ApplyBuiltCluster` function to the framework to avoid building a Cluster twice if the result types are needed in testing. This helps to ensure that the Release generated is the same as applied in the case where `cluster.Build()` is called within a test case to access the generated properties.

## [1.0.1] - 2024-06-13

### Fixed

- Upgraded `releases` SDK to latest so the date of Release CRs is set to the current date instead of matching the latest from Git.

## [1.0.0] - 2024-06-10

### Breaking Change

- The `cluster.Build()` function now returns a `BuiltCluster` type containing the App, ConfigMaps and (new) Release types instead of having them returned as individual return values.

### Added

- Added support for creating and deleting a Release CR for providers that have been updated to support it.
- The schema for Releases are added to the default Kubernetes Client

### Changed

- The `cluster.Build()` function will now only return a default-apps App and ConfigMap if the provider still supports it.

## [0.22.0] - 2024-05-20

### Added

- If relevant env vars are found populate the Cluster Apps and Org CRs with labels containing the Tekton run names

## [0.21.0] - 2024-05-14

### Added

- Add support for unified cluster-aws app. With cluster-aws v0.76.0 and newer, default apps are deployed with cluster-aws and default-apps-aws app is not deployed anymore.

## [0.20.1] - 2024-05-13

### Changed

- Improve reliability of cluster deletion by ignoring possible network flake errors when checking if a resource has been deleted

## [0.20.0] - 2024-05-11

### Breaking Change

- Removed `application.DefaultAppsValues` in favour of getting the values from the cluster values instead.

## [0.19.1] - 2024-05-09

### Changed

- Change double quoted log message with single quotes to make them more readable when displayed in the json output of Ginkgo

## [0.19.0] - 2024-05-06

### Changed

- Better log message for app status
- Improve error message when `E2E_KUBECONFIG` points to a non-existing file
- Show finalizers if object still exists
- Do not unnecessarily allocate TTY for running commands, return stderr content even if command fails with error exit code

## [0.18.0] - 2024-04-18

### Added

- Add new WaitConditions to check for Cluster API status conditions.

## [0.17.0] - 2024-04-02

### Added

- Added a `GetClusterName` function that returns the friendly name of the cluster from the kubeconfig

## [0.16.0] - 2024-03-11

### Added

- Add possibility to exec a command in a pod.

## [0.15.0] - 2024-02-26

### Fixed

- Safely handle an empty values file being provided by replacing it with a single newline character

### Changed

- Updated `.WithVersion()` to better handle sha based versions and set the catalog to the currently set catalog with a `-test` suffix (instead of hardcoded to `cluster-test`)

## [0.14.0] - 2023-12-04

### Changed

- Increased the character length of the random cluster name to 20 characters

## [0.13.0] - 2023-11-30

### Added

- Added a custom unmarshaller to `application.ClusterValues` to dynamically handle both the old and new values schemas while we migrate all cluster apps

### Changed

- Bumped `golangci-lint` to latest version in CI

## [0.12.5] - 2023-11-09

## [0.12.4] - 2023-11-09

## [0.12.3] - 2023-11-09

## [0.12.2] - 2023-11-07

### Added

- Add `oidc` plugin for controller runtime client creation in order to be able use OIDC kubeconfigs for local testing.

## [0.12.1] - 2023-11-03

### Fixed

- Ensure `testuser` isn't reapplied when `ApplyCluster` is called again (e.g. during the upgrade tests)

## [0.12.0] - 2023-11-02

### Changed

- Instead of relying on the CAPI-generated kubeconfig we now create a specific ServiceAccount in the workload cluster and authenticate as that for the test suites.

## [0.11.0] - 2023-10-27

### Changed

- Updated `GetExpectedControlPlaneReplicas` to handle managed clusters (e.g. EKS) and return `0` if no control plane CR is found.

## [0.10.1] - 2023-10-27

### Added

- Add provider EKS.

## [0.10.0] - 2023-10-06

### Added

- Added `GetExpectedControlPlaneReplicas` function to get expected number of control plane nodes from `KubeadmControlPlane` resource

## [0.9.0] - 2023-10-05

### Changed

- Reduce the `DefaultTimeout` value from 60 min to 30 min

## [0.8.0] - 2023-09-27

### Changed

- Modify kubeconfig of workload clusters to use DNS hostname of server also when an AWS ELB dns is found.

## [0.7.0] - 2023-09-15

## [0.6.1] - 2023-09-15

### Fixed

- Correctly set the namespace on Applications

### Added

- Added a `GetInstallNamespace` helper function for Application
- Added `DeleteApp` helper function to remove an App CR and its ConfigMap from the cluster

## [0.6.0] - 2023-09-14

### Added

- Added `WithInstallNamespace` and `WithClusterName` to Application to support installing apps into workload clusters
- Added error handler to ensure a `ClusterName` is provided with an Application if `InCluster` is set to `false`
- Added `DeployApp` and `DeployAppManifests` helpers to ensure that App CRs and their ConfigMaps are installed in the correct order.

### Fixed

- Correctly set the `app.Spec.KubeConfig.Context.Name` to the value used by CAPI

## [0.5.0] - 2023-09-14

### Added

- Check for `-app` suffix variations when failing to lookup an apps releases

## [0.4.0] - 2023-09-12

### Added

- Added `IsAllAppStatus` wait condition for checking a list of apps all have an expected status (e.g. "deployed")
- Added `IsAppDeployed` and `IsAllAppDeployed` helper functions that wrap around `IsAppStatus` and `IsAllAppStatus`

## [0.3.1] - 2023-08-31

### Fixed

- Correctly handle both types of NodePools in our values yaml

## [0.3.0] - 2023-08-24

### Changed

- Allow setting the `Organization` when modeling an `Application`, as that's what will be used by `kubectl-gs` to determine the app namespace.

## [0.2.0] - 2023-08-17

- Support passing additional template values to Application. This changes the signature of `WithValues` and `WithValuesFile` when creating ClusterApps.

## [0.1.1] - 2023-07-28

### Added

- Support a `GITHUB_TOKEN_FILE` environment variable that points to a file location containing the GitHub token

## [0.1.0] - 2023-07-27

### Added

- `CreateOrUpdate` function added to the kube client that allows you to create or overwrite the given resource in the cluster.
- `IsAppStatus` and `IsAppVersion` wait conditions to check for an app being in an expected release status and expected version deployed.
- `GetApp` function to get an App resource from the MC
- `GetConfigMap` function to get a ConfigMap from the MC

### Changed

- `ApplyCluster` can now be called again with an updated Cluster resource to update the Apps in the MC
- `GetAppAndValues` now takes in a context argument to be consistent with the other helper functions

## [0.0.18] - 2023-07-20

### Fixed

- Correctly get resource kind for logging

## [0.0.17] - 2023-07-20

### Changed

- Improved log message when waiting for resource to be created/deleted so that it includes the kind of resource being waited for

## [0.0.16] - 2023-07-11

### Added

- If a `GITHUB_TOKEN` env var is found, use it when making API calls to GitHub

## [0.0.15] - 2023-07-07

### Added

- Add base domain to ClusterValues

### Changed

- Bumped go modules

## [0.0.14] - 2023-06-01

### Added

- Add DoesNotHaveLabels controller-runtime ListOption. This will check if a
  label does not exist on an option when listing and deleting Objects.

### Changed

- AreNumNodesReady and AreNumNodesReadyWithinRange now accept variadic
  arguments as list options.

## [0.0.13] - 2023-05-25

## [0.0.12] - 2023-05-16

### Added

- Builder for specifying extraConfigs for (cluster) app called `WithExtraConfigs`.

### Changed

- Add DefaultAppsValues
- Save *rest.Config instead of raw config in the kubernetes client wrapper

## [0.0.11] - 2023-05-11

### Changed

- Wait for successful Org deletion when deleting cluster

## [0.0.10] - 2023-05-10

### Added

- Add `GetHelmValues` function to controller-runtime client wrapper. This will
  get the full values for a Helm release and unmarshal them into a user
  provided struct.

## [0.0.9] - 2023-04-26

### Added

- Add `Consistently` function. This takes in a function that returns an error and
  runs it for a specified period, stopping on the first error.

## [0.0.8] - 2023-04-13

### Added

- Add `LoadCluster` function. This will return a Cluster object constructed
  from an existing WC on the targeted MC (using the cluster and default-apps
  App CRs). The cluster is specified with the `E2E_WC_NAME` and
  `E2E_WC_NAMESPACE` env vars. It returns nil if they are not set.

## [0.0.7] - 2023-03-31

### Changed

- Version override values are now provided using a single env var (`E2E_OVERRIDE_VERSIONS`)

## [0.0.6] - 2023-03-28

### Added

- Ability to override App version from environment variable

## [0.0.5] - 2023-03-27

### Added

- Ability to use an MC kubeconfig with multiple contexts and switch between them

### Removed

- Removed `NewWithKubeconfig` function in favour of always using the env var for the path.

## [0.0.4] - 2023-03-24

### Fixed

- Lint issues (ignored returns)
- Cluster app namespace if using constructors random org

### Chore

- Added CircleCI configuration for linting and unit tests
- Added some ignores for nancy until a fix is available for the vulnerabilities

## [0.0.3] - 2023-03-24

### Fixed

- Fix App unit tests (version lookup)

## [0.0.2] - 2023-03-20

### Changed

- Modify kubeconfig of workload clusters to use DNS hostname of server if an IP address is found (required for CAPG clusters)

## [0.0.1] - 2023-03-16

- Added initial framework layout
- Added Kubernetes client extended from controller-runtime client

[Unreleased]: https://github.com/giantswarm/clustertest/compare/v5.6.8...HEAD
[5.6.8]: https://github.com/giantswarm/clustertest/compare/v5.6.7...v5.6.8
[5.6.7]: https://github.com/giantswarm/clustertest/compare/v5.6.6...v5.6.7
[5.6.6]: https://github.com/giantswarm/clustertest/compare/v5.6.5...v5.6.6
[5.6.5]: https://github.com/giantswarm/clustertest/compare/v5.6.4...v5.6.5
[5.6.4]: https://github.com/giantswarm/clustertest/compare/v5.6.3...v5.6.4
[5.6.3]: https://github.com/giantswarm/clustertest/compare/v5.6.2...v5.6.3
[5.6.2]: https://github.com/giantswarm/clustertest/compare/v5.6.1...v5.6.2
[5.6.1]: https://github.com/giantswarm/clustertest/compare/v5.6.0...v5.6.1
[5.6.0]: https://github.com/giantswarm/clustertest/compare/v5.5.5...v5.6.0
[5.5.5]: https://github.com/giantswarm/clustertest/compare/v5.5.4...v5.5.5
[5.5.4]: https://github.com/giantswarm/clustertest/compare/v5.5.3...v5.5.4
[5.5.3]: https://github.com/giantswarm/clustertest/compare/v5.5.2...v5.5.3
[5.5.2]: https://github.com/giantswarm/clustertest/compare/v5.5.1...v5.5.2
[5.5.1]: https://github.com/giantswarm/clustertest/compare/v5.5.0...v5.5.1
[5.5.0]: https://github.com/giantswarm/clustertest/compare/v5.4.0...v5.5.0
[5.4.0]: https://github.com/giantswarm/clustertest/compare/v5.3.1...v5.4.0
[5.3.1]: https://github.com/giantswarm/clustertest/compare/v5.3.0...v5.3.1
[5.3.0]: https://github.com/giantswarm/clustertest/compare/v5.2.0...v5.3.0
[5.2.0]: https://github.com/giantswarm/clustertest/compare/v5.1.0...v5.2.0
[5.1.0]: https://github.com/giantswarm/clustertest/compare/v5.0.1...v5.1.0
[5.0.1]: https://github.com/giantswarm/clustertest/compare/v5.0.0...v5.0.1
[5.0.0]: https://github.com/giantswarm/clustertest/compare/v4.3.1...v5.0.0
[4.3.1]: https://github.com/giantswarm/clustertest/compare/v4.3.0...v4.3.1
[4.3.0]: https://github.com/giantswarm/clustertest/compare/v4.2.0...v4.3.0
[4.2.0]: https://github.com/giantswarm/clustertest/compare/v4.1.0...v4.2.0
[4.1.0]: https://github.com/giantswarm/clustertest/compare/v4.0.1...v4.1.0
[4.0.1]: https://github.com/giantswarm/clustertest/compare/v4.0.0...v4.0.1
[4.0.0]: https://github.com/giantswarm/clustertest/compare/v3.3.0...v4.0.0
[3.3.0]: https://github.com/giantswarm/clustertest/compare/v3.2.0...v3.3.0
[3.2.0]: https://github.com/giantswarm/clustertest/compare/v3.1.3...v3.2.0
[3.1.3]: https://github.com/giantswarm/clustertest/compare/v3.1.2...v3.1.3
[3.1.2]: https://github.com/giantswarm/clustertest/compare/v3.1.1...v3.1.2
[3.1.1]: https://github.com/giantswarm/clustertest/compare/v3.1.0...v3.1.1
[3.1.0]: https://github.com/giantswarm/clustertest/compare/v3.0.0...v3.1.0
[3.0.0]: https://github.com/giantswarm/clustertest/compare/v2.2.2...v3.0.0
[2.2.2]: https://github.com/giantswarm/clustertest/compare/v2.2.1...v2.2.2
[2.2.1]: https://github.com/giantswarm/clustertest/compare/v2.2.0...v2.2.1
[2.2.0]: https://github.com/giantswarm/clustertest/compare/v2.1.2...v2.2.0
[2.1.2]: https://github.com/giantswarm/clustertest/compare/v2.1.1...v2.1.2
[2.1.1]: https://github.com/giantswarm/clustertest/compare/v2.1.0...v2.1.1
[2.1.0]: https://github.com/giantswarm/clustertest/compare/v2.0.3...v2.1.0
[2.0.3]: https://github.com/giantswarm/clustertest/compare/v2.0.2...v2.0.3
[2.0.2]: https://github.com/giantswarm/clustertest/compare/v2.0.1...v2.0.2
[2.0.1]: https://github.com/giantswarm/clustertest/compare/v2.0.0...v2.0.1
[2.0.0]: https://github.com/giantswarm/clustertest/compare/v1.41.0...v2.0.0
[1.41.0]: https://github.com/giantswarm/clustertest/compare/v1.40.0...v1.41.0
[1.40.0]: https://github.com/giantswarm/clustertest/compare/v1.39.3...v1.40.0
[1.39.3]: https://github.com/giantswarm/clustertest/compare/v1.39.2...v1.39.3
[1.39.2]: https://github.com/giantswarm/clustertest/compare/v1.39.1...v1.39.2
[1.39.1]: https://github.com/giantswarm/clustertest/compare/v1.39.0...v1.39.1
[1.39.0]: https://github.com/giantswarm/clustertest/compare/v1.38.2...v1.39.0
[1.38.2]: https://github.com/giantswarm/clustertest/compare/v1.38.1...v1.38.2
[1.38.1]: https://github.com/giantswarm/clustertest/compare/v1.38.0...v1.38.1
[1.38.0]: https://github.com/giantswarm/clustertest/compare/v1.37.0...v1.38.0
[1.37.0]: https://github.com/giantswarm/clustertest/compare/v1.36.0...v1.37.0
[1.36.0]: https://github.com/giantswarm/clustertest/compare/v1.35.0...v1.36.0
[1.35.0]: https://github.com/giantswarm/clustertest/compare/v1.34.0...v1.35.0
[1.34.0]: https://github.com/giantswarm/clustertest/compare/v1.33.0...v1.34.0
[1.33.0]: https://github.com/giantswarm/clustertest/compare/v1.32.1...v1.33.0
[1.32.1]: https://github.com/giantswarm/clustertest/compare/v1.32.0...v1.32.1
[1.32.0]: https://github.com/giantswarm/clustertest/compare/v1.31.0...v1.32.0
[1.31.0]: https://github.com/giantswarm/clustertest/compare/v1.30.2...v1.31.0
[1.30.2]: https://github.com/giantswarm/clustertest/compare/v1.30.1...v1.30.2
[1.30.1]: https://github.com/giantswarm/clustertest/compare/v1.30.0...v1.30.1
[1.30.0]: https://github.com/giantswarm/clustertest/compare/v1.29.0...v1.30.0
[1.29.0]: https://github.com/giantswarm/clustertest/compare/v1.28.0...v1.29.0
[1.28.0]: https://github.com/giantswarm/clustertest/compare/v1.27.3...v1.28.0
[1.27.3]: https://github.com/giantswarm/clustertest/compare/v1.27.2...v1.27.3
[1.27.2]: https://github.com/giantswarm/clustertest/compare/v1.27.1...v1.27.2
[1.27.1]: https://github.com/giantswarm/clustertest/compare/v1.27.0...v1.27.1
[1.27.0]: https://github.com/giantswarm/clustertest/compare/v1.26.1...v1.27.0
[1.26.1]: https://github.com/giantswarm/clustertest/compare/v1.26.0...v1.26.1
[1.26.0]: https://github.com/giantswarm/clustertest/compare/v1.25.0...v1.26.0
[1.25.0]: https://github.com/giantswarm/clustertest/compare/v1.24.1...v1.25.0
[1.24.1]: https://github.com/giantswarm/clustertest/compare/v1.24.0...v1.24.1
[1.24.0]: https://github.com/giantswarm/clustertest/compare/v1.23.0...v1.24.0
[1.23.0]: https://github.com/giantswarm/clustertest/compare/v1.22.0...v1.23.0
[1.22.0]: https://github.com/giantswarm/clustertest/compare/v1.21.1...v1.22.0
[1.21.1]: https://github.com/giantswarm/clustertest/compare/v1.21.0...v1.21.1
[1.21.0]: https://github.com/giantswarm/clustertest/compare/v1.20.0...v1.21.0
[1.20.0]: https://github.com/giantswarm/clustertest/compare/v1.19.0...v1.20.0
[1.19.0]: https://github.com/giantswarm/clustertest/compare/v1.18.0...v1.19.0
[1.18.0]: https://github.com/giantswarm/clustertest/compare/v1.17.1...v1.18.0
[1.17.1]: https://github.com/giantswarm/clustertest/compare/v1.17.0...v1.17.1
[1.17.0]: https://github.com/giantswarm/clustertest/compare/v1.16.2...v1.17.0
[1.16.2]: https://github.com/giantswarm/clustertest/compare/v1.16.1...v1.16.2
[1.16.1]: https://github.com/giantswarm/clustertest/compare/v1.16.0...v1.16.1
[1.16.0]: https://github.com/giantswarm/clustertest/compare/v1.15.0...v1.16.0
[1.15.0]: https://github.com/giantswarm/clustertest/compare/v1.14.0...v1.15.0
[1.14.0]: https://github.com/giantswarm/clustertest/compare/v1.13.0...v1.14.0
[1.13.0]: https://github.com/giantswarm/clustertest/compare/v1.12.0...v1.13.0
[1.12.0]: https://github.com/giantswarm/clustertest/compare/v1.11.1...v1.12.0
[1.11.1]: https://github.com/giantswarm/clustertest/compare/v1.11.0...v1.11.1
[1.11.0]: https://github.com/giantswarm/clustertest/compare/v1.10.1...v1.11.0
[1.10.1]: https://github.com/giantswarm/clustertest/compare/v1.10.0...v1.10.1
[1.10.0]: https://github.com/giantswarm/clustertest/compare/v1.9.0...v1.10.0
[1.9.0]: https://github.com/giantswarm/clustertest/compare/v1.8.0...v1.9.0
[1.8.0]: https://github.com/giantswarm/clustertest/compare/v1.7.0...v1.8.0
[1.7.0]: https://github.com/giantswarm/clustertest/compare/v1.6.0...v1.7.0
[1.6.0]: https://github.com/giantswarm/clustertest/compare/v1.5.0...v1.6.0
[1.5.0]: https://github.com/giantswarm/clustertest/compare/v1.4.0...v1.5.0
[1.4.0]: https://github.com/giantswarm/clustertest/compare/v1.3.1...v1.4.0
[1.3.1]: https://github.com/giantswarm/clustertest/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/giantswarm/clustertest/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/giantswarm/clustertest/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/giantswarm/clustertest/compare/v1.0.1...v1.1.0
[1.0.1]: https://github.com/giantswarm/clustertest/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/giantswarm/clustertest/compare/v0.22.0...v1.0.0
[0.22.0]: https://github.com/giantswarm/clustertest/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/giantswarm/clustertest/compare/v0.20.1...v0.21.0
[0.20.1]: https://github.com/giantswarm/clustertest/compare/v0.20.0...v0.20.1
[0.20.0]: https://github.com/giantswarm/clustertest/compare/v0.19.1...v0.20.0
[0.19.1]: https://github.com/giantswarm/clustertest/compare/v0.19.0...v0.19.1
[0.19.0]: https://github.com/giantswarm/clustertest/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/giantswarm/clustertest/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/giantswarm/clustertest/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/giantswarm/clustertest/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/giantswarm/clustertest/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/giantswarm/clustertest/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/giantswarm/clustertest/compare/v0.12.5...v0.13.0
[0.12.5]: https://github.com/giantswarm/clustertest/compare/v0.12.4...v0.12.5
[0.12.4]: https://github.com/giantswarm/clustertest/compare/v0.12.3...v0.12.4
[0.12.3]: https://github.com/giantswarm/clustertest/compare/v0.12.2...v0.12.3
[0.12.2]: https://github.com/giantswarm/clustertest/compare/v0.12.1...v0.12.2
[0.12.1]: https://github.com/giantswarm/clustertest/compare/v0.12.0...v0.12.1
[0.12.0]: https://github.com/giantswarm/clustertest/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/giantswarm/clustertest/compare/v0.10.1...v0.11.0
[0.10.1]: https://github.com/giantswarm/clustertest/compare/v0.10.0...v0.10.1
[0.10.0]: https://github.com/giantswarm/clustertest/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/giantswarm/clustertest/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/giantswarm/clustertest/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/giantswarm/clustertest/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/giantswarm/clustertest/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/giantswarm/clustertest/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/giantswarm/clustertest/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/giantswarm/clustertest/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/giantswarm/clustertest/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/giantswarm/clustertest/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/giantswarm/clustertest/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/giantswarm/clustertest/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/giantswarm/clustertest/compare/v0.0.18...v0.1.0
[0.0.18]: https://github.com/giantswarm/clustertest/compare/v0.0.17...v0.0.18
[0.0.17]: https://github.com/giantswarm/clustertest/compare/v0.0.16...v0.0.17
[0.0.16]: https://github.com/giantswarm/clustertest/compare/v0.0.15...v0.0.16
[0.0.15]: https://github.com/giantswarm/clustertest/compare/v0.0.14...v0.0.15
[0.0.14]: https://github.com/giantswarm/clustertest/compare/v0.0.13...v0.0.14
[0.0.13]: https://github.com/giantswarm/clustertest/compare/v0.0.12...v0.0.13
[0.0.12]: https://github.com/giantswarm/clustertest/compare/v0.0.11...v0.0.12
[0.0.11]: https://github.com/giantswarm/clustertest/compare/v0.0.10...v0.0.11
[0.0.10]: https://github.com/giantswarm/clustertest/compare/v0.0.9...v0.0.10
[0.0.9]: https://github.com/giantswarm/clustertest/compare/v0.0.8...v0.0.9
[0.0.8]: https://github.com/giantswarm/clustertest/compare/v0.0.7...v0.0.8
[0.0.7]: https://github.com/giantswarm/clustertest/compare/v0.0.6...v0.0.7
[0.0.6]: https://github.com/giantswarm/clustertest/compare/v0.0.5...v0.0.6
[0.0.5]: https://github.com/giantswarm/clustertest/compare/v0.0.4...v0.0.5
[0.0.4]: https://github.com/giantswarm/clustertest/compare/v0.0.3...v0.0.4
[0.0.3]: https://github.com/giantswarm/clustertest/compare/v0.0.2...v0.0.3
[0.0.2]: https://github.com/giantswarm/clustertest/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/giantswarm/clustertest/releases/tag/v0.0.1

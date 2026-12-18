## v1.6.3
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v1.6.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v1.6.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v1.6.0
- `v2api`:
  - **Feature:** Add endpoints to manage instance updates: `GetUpdates` (current update availability/settings), `TriggerUpdate` (start an update) and `UpdateUpdatesSettings` (configure automatic updates). Adds an `InstanceStatus` field (new `InstanceInstanceStatus` enum) to the `Instance` model
- `v1api`:
  - **Improvement:** Clarified the deprecation notice wording for the `v1api` package

## v1.5.0
- **Breaking change:** Removal of deprecated compatibility layer previously found in the root of the SDK module

## v1.4.0
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.0` to `v0.27.1`
- `v2api`:
  - **Breaking Change:** Field `IsmJitter` in `InstanceParameters` model changed from *float32 to *float64
- `v1api`:
  - **Breaking Change:** Field `IsmJitter` in `InstanceParameters` model changed from *float32 to *float64
  - **Deprecation:** The `v1api` is deprecated and is planned to retire on 1 October 2027. Use the regional v2 api.

## v1.3.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v1.3.0
- **Breaking Change/Fix:** `CreateBackup` operation now returns `*CreateBackupResponseItem` instead of `[]CreateBackupResponseItem`
  The go type now correctly models the actual JSON response, this operation was broken beforehand.
- `v1api`:
  - **Breaking Change/Fix:** `CreateBackup` operation now returns `*CreateBackupResponseItem` instead of `[]CreateBackupResponseItem`
    The go type now correctly models the actual JSON response, this operation was broken beforehand.
  - **Breaking Change/Fix:** `ListBackups` operation now returns `[]Backup` instead of `*ListBackupsResponse` (response type also removed)
    The go type now correctly models the actual JSON response, this operation was broken beforehand. This aligns `v1api` with the fix already applied to `v2api` in v1.2.0.
- `v2api`:
  - **Breaking Change/Fix:** `CreateBackup` operation now returns `*CreateBackupResponseItem` instead of `[]CreateBackupResponseItem`
    The go type now correctly models the actual JSON response, this operation was broken beforehand.

## v1.2.1
- `v1api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
- `v2api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)

## v1.2.0
- **Breaking Change/Fix:** `ListBackups` operation now returns `[]Backup` instead of `*ListBackupsResponse` (response type also removed)
  The go type now correctly models the actual JSON response, this operation was broken beforehand.
- `v2api`:
  - **Breaking Change/Fix:** `ListBackups` operation now returns `[]Backup` instead of `*ListBackupsResponse` (response type also removed)
    The go type now correctly models the actual JSON response, this operation was broken beforehand.

## v1.1.0
- `v2api`: 
  - **Feature**: Added wait handlers

## v1.0.1
- `v1api`:
  - **Improvement**: Improve http error handling

## v1.0.0
- `v2api`:
  - New package which can be used for communication with the logme v2 API
  - **Breaking Change:** The region is no longer specified within the client configuration. Instead, the region must be passed as a parameter to any region-specific request.
  - **Deprecation:** `FluentdTls`, `FluentdTlsCiphers`, `FluentdTlsMaxVersion`, `FluentdTlsMinVersion`, `FluentdTlsVersion`, `OpensearchTlsCiphers`, `OpensearchTlsProtocols` from `InstanceParameters` model are deprecated and will be removed 2026-12-12.
- `v1api`:
  - **Feature:** Added optional `CreateCredentialsPayload` to `ApiCreateCredentialsRequest`.
  - **Deprecation:** `FluentdTls`, `FluentdTlsCiphers`, `FluentdTlsMaxVersion`, `FluentdTlsMinVersion`, `FluentdTlsVersion`, `OpensearchTlsCiphers`, `OpensearchTlsProtocols` from `InstanceParameters` model are deprecated and will be removed 2026-12-12.

## v0.30.0
- **Feature:** Introduce enums for various attributes

## v0.29.0
- `v1api`
  - **Improvement**: Use new `WaiterHandler` struct in the LogMe WaitHandler

## v0.28.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.25.0` to `v0.26.0`

## v0.28.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.1` to `v0.25.0`

## v0.28.0
- Minimal go version is now Go 1.25

## v0.27.3
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.0` to `v0.24.1`

## v0.27.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.23.0` to `v0.24.0`

## v0.27.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.22.0` to `v0.23.0`

## v0.27.0
- **Bugfix:** Disable strict decoding of API responses
- **Feature:** Add `AdditionalProperties` fields to model structs

## v0.26.0
- **Feature:** Introduction of multi API version support for the logme SDK module. For more details please see the announcement on GitHub: https://github.com/stackitcloud/stackit-sdk-go/discussions/5062
- `v1api`: New package which should be used for communication with the STACKIT logme API in the future
- **Deprecation:** The contents in the root of this SDK module including the `wait` package are marked as deprecated and will be removed after 2026-09-30. Switch to the new `v1api` package instead.
- **Dependencies:** Bump STACKIT SDK core module from `v0.21.1` to `v0.22.0`

## v0.25.6
- Bump STACKIT SDK core module from `v0.21.0` to `v0.21.1`

## v0.25.5
- **Dependencies**: Bump `github.com/golang-jwt/jwt/v5` from `v5.3.0` to `v5.3.1`

## v0.25.4
- **Bugfix:** Correctly handle file closing for file uploads
- Bump STACKIT SDK core module from `v0.20.1` to `v0.21.0`

## v0.25.3
  - Bump STACKIT SDK core module from `v0.20.0` to `v0.20.1`

## v0.25.2
  - Bump STACKIT SDK core module from `v0.19.0` to `v0.20.0`

## v0.25.1
  - **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.2.2` to `v5.2.3`

## v0.25.0
- Add `required:"true"` tags to model structs

## v0.24.1 (2025-06-04)
- **Bugfix:** Adjusted `UnmarshalJSON` function to use enum types and added tests for enums

## v0.24.0 (2025-05-15)
- **Breaking change:** Introduce interfaces for `APIClient` and the request structs

## v0.23.0 (2025-05-14)
- **Breaking change:** Introduce typed enum constants for status attributes

## v0.22.2 (2025-05-09)
- **Feature:** Update user-agent header

## v0.22.1 (2025-04-29)
- **Bugfix:** Correctly handle empty payload in body

## v0.22.0 (2025-04-03)
  - **Feature:** Adapt constants to evolved API.

## v0.21.2 (2025-04-02)
- **Bugfix:** `PartialUpdateInstanceWaitHandler` does not finish when update is succeeded
- **Deprecation:** Deprecated `InstanceStateSuccess`, `InstanceStateFailed`, `InstanceTypeCreate`, `InstanceTypeUpdate`, `InstanceTypeDelete` and will be removed after 2nd October 2025

## v0.21.1 (2025-03-19)
- **Internal:** Backwards compatible change to generated code

## v0.21.0 (2025-02-21)
- **New:** Minimal go version is now Go 1.21

## v0.20.2 (2025-01-20)

- **Bugfix:** Remove mistakenly implemented `syslog-use-udp`. Does not exist.

## v0.20.1 (2024-12-17)

- **Bugfix:** Correctly handle nullable attributes in model types

## v0.20.0 (2024-10-14)

- **Feature:** Add support for nullable models

## v0.19.0 (2024-09-02)

- **Breaking changes:** `GetMetricsResponse` fields have changed data types
  - `CpuLoadPercent`, `Load1`, `Load15` and `Load5` are now `*float64`
  - `ParachuteDiskEphemeralActivated` and `ParachuteDiskPersistentActivated` are now `*bool`

## v0.18.0 (2024-08-01)

- **Feature:** `Plan` has a new field `SkuName`

## v0.17.0 (2024-07-10)

- **Bugfix:** Fix marking of deprecated struct fields. Potential breaking change for users with linters that treat deprecations as errors.

## v0.16.0 (2024-06-19)

- **Feature**: New methods `CreateBackup`, `DownloadBackup`, `ListRestores`,`UpdateBackupsConfig`, `TriggerRecreate`, `TriggerRestart`, `TriggerRestore` to manage the backup and restoration of an instance.
- **Breaking change**: `Groks` parameter in `InstanceParameters` model is now of type `InstanceParametersGroksInner` (previously `map[string]interface{}`)

## v0.15.0 (2024-05-29)

- **Feature**: `GetMetricsResponse` has new fields: `Load1`, `Load15`, `Load5`, `OpenSearchDashboardUrl`
- **Breaking change**: Deleted unused data type

## v0.14.0 (2024-05-13)

- **Feature**: New method `GetMetrics` to get the latest metrics for cpu load, memory and disk usage for an instance
- **Feature**: New method `ListBackups` to list the backups for an instance
- **Breaking change**: `ListMetricsResponse` type (previously unused) renamed to `GetMetricsResponse`
- **Breaking change**: Deleted unused data types

## v0.13.0 (2024-04-11)

- **Breaking change**: Fields removed from `RawCredentials`: `RouteServiceUrl`, `SyslogDrainUrl`, `VolumeMounts`.
- **Breaking change**: Fields removed from `Credentials`: `Hosts`, `HttpApiUri`, `Name`, `Protocols`
- **Feature**: `Credentials` has a new field `SyslogDrainUrl`

## v0.12.0 (2024-04-11)

- Set config.ContextHTTPRequest in Execute method
- Support WithMiddleware configuration option in the client
- Update `core` to [`v0.12.0`](../../core/CHANGELOG.md#v0120-2024-04-11)

## v0.11.0 (2024-04-02)

- **Feature:** `InstanceParameters` has new fields `FluentdTcp`, `FluentdTls`, `FluentdTlsCiphers`, `FluentdTlsMaxVersion`, `FluentdTlsMinVersion`, `FluentdTlsVersion`, `FluentdUdp`, `Groks`, `IsmDeletionAfter`, `IsmJitter`, `IsmJobInterval`, `JavaHeapspace`, `JavaMaxmetaspace`, `OpensearchTlsCiphers`, `OpensearchTlsProtocols`, and `SyslogUseUdp`
- **Feature:** `Offering` has a new field `Lifecycle`
- **Feature:** `Instance` has new fields `OfferingVersion`, `PlanName`, and `Status`

## v0.10.1 (2024-02-28)

- Update `core` to [`v0.10.0`](../../core/CHANGELOG.md#v0100-2024-02-27)

## v0.10.0 (2024-02-02)

- **Feature**: `Instance` has a new field `OfferingName`
- Update `core` to `v0.7.7`. The `http.request` context is now passed in the client `Do` call.

## v0.9.2 (2024-01-24)

- **Bug fix**: `NewAPIClient` now initializes a new client instead of using `http.DefaultClient` ([#236](https://github.com/stackitcloud/stackit-sdk-go/issues/236))

## v0.9.1 (2024-01-15)

- Add license and notice files

## v0.9.0 (2024-01-09)

- **Feature:** `PartialUpdateInstance` can be used to update the instance's name
- **Feature:** `InstanceParameters` has a new setting `MaxDiskThreshold`
- **Feature:** `ListMetricsResponse` has new fields regarding ephemeral disk
- Dependency updates

## v0.8.1 (2023-12-22)

- Dependency updates

## v0.8.0 (2023-12-20)

API methods, structs and waiters were renamed to have the same look and feel across all services and according to user feedback.

- Changed methods:
  - `GetCredentialsIds` renamed to `ListCredentials`
  - `GetInstances` renamed to `ListInstances`
  - `GetOfferings` renamed to `ListOfferings`
  - `UpdateInstance` renamed to `PartialUpdateInstance`
- Changed structs:
  - `CredentialsIdsResponse` renamed to `ListCredentialsResponse`
  - `InstanceBackup` renamed to `Backup`
  - `InstanceBackupsList` renamed to `ListBackupsResponse`
  - `InstanceId` renamed to `CreateInstanceResponse`
  - `InstanceList` renamed to `ListInstancesResponse`
  - `InstanceMetrics` renamed to `ListMetricsResponse`
  - `LastOperation` renamed to `InstanceLastOperation`
  - `OfferingList` renamed to `ListOfferingsResponse`
  - `UpdateInstancePayload` renamed to `PartialUpdateInstancePayload`
    Changed waiters:
  - `UpdateInstanceWaitHandler` renamed to `PartialUpdateInstanceWaitHandler`

## v0.7.0 (2023-11-10)

- Manage your STACKIT Logme resources: `Instance`, `Credentials`, `Offerings`
- Waiters for async operations: `CreateInstanceWaitHandler`, `UpdateInstanceWaitHandler`, `DeleteInstanceWaitHandler`, `CreateCredentialsWaitHandler`, `DeleteCredentialsWaitHandler`
- [Usage example](https://github.com/stackitcloud/stackit-sdk-go/tree/main/examples/logme)

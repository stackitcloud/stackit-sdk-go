## v0.7.4
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v0.7.3
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v0.7.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v0.7.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v0.7.0
- `v1api`:
  - **Feature:** Add backflush job operations (`CreateOrganizationBackflushJob`, `CreateFolderBackflushJob`, `CreateProjectBackflushJob`, `GetOrganizationBackflushJob`, `GetFolderBackflushJob`, `GetProjectBackflushJob`, `ListOrganizationBackflushJobs`, `ListFolderBackflushJobs`, `ListProjectBackflushJobs`) and related models
  - **Feature:** Add waiters `CreateOrganizationBackflushJobWaitHandler`, `CreateFolderBackflushJobWaitHandler` and `CreateProjectBackflushJobWaitHandler`
  - **Feature:** Add optional `ResourceLabels` field to `CreateOrUpdateOrganizationTelemetryLinkPayload`, `CreateOrUpdateFolderTelemetryLinkPayload`, `CreateOrUpdateProjectTelemetryLinkPayload`, `PartialUpdateOrganizationTelemetryLinkPayload`, `PartialUpdateFolderTelemetryLinkPayload`, `PartialUpdateProjectTelemetryLinkPayload` and `TelemetryLinkResponse`
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.0` to `v0.27.1`

## v0.6.0
- `v1api`:
  - **Breaking Change:** `Enabled` field of `CreateOrUpdateFolderTelemetryLinkPayload`, `CreateOrUpdateOrganizationTelemetryLinkPayload` and `CreateOrUpdateProjectTelemetryLinkPayload` changed from `bool` to `*bool` and is no longer required (defaults to `true`). `NewCreateOrUpdate*TelemetryLinkPayload` constructors drop the `enabled` param
- `v1betaapi`:
  - **Breaking Change:** `Enabled` field of `CreateOrUpdateFolderTelemetryLinkPayload`, `CreateOrUpdateOrganizationTelemetryLinkPayload` and `CreateOrUpdateProjectTelemetryLinkPayload` changed from `bool` to `*bool` and is no longer required (defaults to `true`). `NewCreateOrUpdate*TelemetryLinkPayload` constructors drop the `enabled` param

## v0.5.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v0.5.1
- `v1api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
  - **Fix:** Escape regex in validate tags of model structs correctly
- `v1betaapi`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
  - **Fix:** Escape regex in validate tags of model structs correctly

## v0.5.0
- **Improvement:** Add validation for `Description` field
- `v1api`: **Improvement:** Add validation for `Description` field

## v0.4.0
- `v1api`: **Feature:** Add support for `If-None-Match` header in `CreateOrUpdateFolderTelemetryLink`, `CreateOrUpdateOrganizationTelemetryLink` and `CreateOrUpdateProjectTelemetryLink`

## v0.3.0
- **New:** v1api API version for STACKIT Telemetry Link

## v0.2.0
- **Feature:** Introduce enums for various attributes

## v0.1.1
- **Improvement**: Use new `WaiterHandler` struct in the TelemetryLink WaitHandler

## v0.1.0
- **New**: API for STACKIT Telemetry Link

## v0.14.4
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v0.14.3
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v0.14.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v0.14.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v0.14.0
- **Breaking change**: Removal of deprecated compatibility layer previously found in the root of the SDK module

## v0.13.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v0.13.1
- `v1beta1api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)

## v0.13.0
- `v1beta1api`:
  - **Feature**: New field `Acl` in `Instance` model struct
- Deprecated SDK layer in root of the module:
  - **Feature**: New field `Acl` in `Instance` model struct

## v0.12.0
- **Feature:** Introduce enums for various attributes

## v0.11.0
- **Improvement:** Use new `WaiterHandler` struct in the Edge WaitHandler
- **Deprecation:** Deprecated `ErrInstanceCreationFailed` and `ErrInstanceIsBeingDeleted` in `wait` package

## v0.10.0
- Align package to latest API specification

## v0.9.2
- **Dependencies:** Bump STACKIT SDK core module to `v0.26.0`

## v0.9.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.1` to `v0.25.0`

## v0.9.0
- Minimal go version is now Go 1.25

## v0.8.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.0` to `v0.24.1`

## v0.8.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.23.0` to `v0.24.0`

## v0.8.0
- `v1beta1api`: Removal of deprecated API client method `ListPlansGlobal`
- Deprecated SDK layer in root of the module: Removal of deprecated API client method `ListPlansGlobal`

## v0.7.0
- `v1beta1api`: New field `MinEdgeHosts` in `Plan` model struct
- Deprecated SDK layer in root of the module: New field `MinEdgeHosts` in `Plan` model struct

## v0.6.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.22.0` to `v0.23.0`

## v0.6.0
- **Bugfix:** Disable strict decoding of API responses
- **Feature:** Add `AdditionalProperties` fields to model structs

## v0.5.0
- **Feature:** Introduction of multi API version support for the edge SDK module. For more details please see the announcement on GitHub: https://github.com/stackitcloud/stackit-sdk-go/discussions/5062
- `v1beta1api`: New package which can be used for communication with the edge v1 beta1 API
- **Deprecation:** The contents in the root of this SDK module including the `wait` package are marked as deprecated and will be removed after 2026-09-30. Switch to the new packages for the available API versions instead.
- **Dependencies:** Bump STACKIT SDK core module from `v0.21.1` to `v0.22.0`

## v0.4.3
- Bump STACKIT SDK core module from `v0.21.0` to `v0.21.1`

## v0.4.2
- **Dependencies**: Bump `github.com/golang-jwt/jwt/v5` from `v5.3.0` to `v5.3.1`

## v0.4.1
- **Bugfix:** Correctly handle file closing for file uploads
- Bump STACKIT SDK core module from `v0.20.1` to `v0.21.0`

## v0.4.0
- **Deprecation:** Deprecated API method `ListPlansGlobal`

## v0.3.0
- **Breaking change:** Rename methods: `PostInstances` to `CreateInstance` and `GetInstances` to `ListInstances`

## v0.2.0
- **Feature:** Add waiter methods for the API

## v0.1.0
- **New:** STACKIT Edge Cloud service

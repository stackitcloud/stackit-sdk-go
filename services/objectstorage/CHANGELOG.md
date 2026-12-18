## v1.15.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v1.15.0
- `v1api`:
  - **Feature** Add new methods `CreateTrustPolicy`, `DeleteTrustPolicy`, `GetTrustPolicy` and `UpdateTrustPolicy` to manage trust policiy
- `v2api`:
  - **Feature** Add new methods `CreateTrustPolicy`, `DeleteTrustPolicy`, `GetTrustPolicy` and `UpdateTrustPolicy` to manage trust policiy

## v1.14.2
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v1.14.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v1.14.0
- `v1api`:
  - **Feature:** New field `TrustPolicy` in `CreateCredentialsGroupPayload` model struct
- `v2api`:
  - **Feature:** New field `TrustPolicy` in `CreateCredentialsGroupPayload` model struct

## v1.13.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v1.13.0
- `v1api`:
  - **Deprecation:** The `v1api` is deprecated and is planned to retire in one year. Use the regional v2 api.

## v1.12.0
- **Breaking change:** Removal of deprecated compatibility layer previously found in the root of the SDK module

## v1.11.0
- `v1api`:
  - **Feature:** New field `Labels` in `ProjectStatus` model struct
  - **Feature:** New API client method `UpdateService`
- `v2api`:
  - **Feature:** New field `Labels` in `ProjectStatus` model struct
  - **Feature:** New API client method `UpdateService`
- Deprecated SDK layer in root of the module:
  - **Feature:** New field `Labels` in `ProjectStatus` model struct
  - **Feature:** New API client method `UpdateService`

## v1.10.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.0` to `v0.27.1`

## v1.10.0
- `v1api`:
  - **Feature:** New model struct `RateLimitError`
  - **Improvement:** Add HTTP 429 rate limit error responses in API operations
  - **Breaking Change:** Field `Expires` in `AccessKey` model is now `NullableString`
  - **Breaking Change:** Field `Expires` in `CreateAccessKeyPayload` model is now `NullableTime`
  - **Breaking Change:** Field `Expires` in `CreateAccessKeyResponse` model is now `NullableString`
- `v2api`:
  - **Feature:** New model struct `RateLimitError`
  - **Improvement:** Add HTTP 429 rate limit error responses in API operations
  - **Breaking Change:** Field `Expires` in `AccessKey` model is now `NullableString`
  - **Breaking Change:** Field `Expires` in `CreateAccessKeyPayload` model is now `NullableTime`
- Deprecated SDK layer in root of the module:
  - **Feature:** New model struct `RateLimitError`
  - **Improvement:** Add HTTP 429 rate limit error responses in API operations
  - **Breaking Change:** Field `Expires` in `AccessKey` model is now `NullableString`
  - **Breaking Change:** Field `Expires` in `CreateAccessKeyPayload` model is now a `time.time` pointer

## v1.9.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v1.9.1
- `v1api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
- `v2api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)

## v1.9.0
- **Feature:** Added `_UNKNOWN_DEFAULT_OPEN_API` fallback value to all enums to handle unknown API values gracefully.

## v1.8.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.25.0` to `v0.26.0`

## v1.8.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.1` to `v0.25.0`

## v1.8.0
- Minimal go version is now Go 1.25

## v1.7.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.0` to `v0.24.1`

## v1.7.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.23.0` to `v0.24.0`

## v1.7.0
- `v1api`:
  - **Feature:** New model structs: `SetDefaultRetentionPayload`, `GetCredentialsGroupResponse`, `DeleteDefaultRetentionResponse`, `DefaultRetentionResponse`, `CredentialsGroupExtended`, `ComplianceLockResponse`
  - **Feature:** New enum type `RetentionMode`
  - **Feature:** New field `ObjectLockEnabled` in `Bucket` model struct
  - **Feature:** New API client methods: `CreateComplianceLock`, `DeleteComplianceLock`, `DeleteDefaultRetention`, `GetComplianceLock`, `GetCredentialsGroup`, `GetDefaultRetention`, `SetDefaultRetention`
  - **Feature:** New method on `ApiCreateBucketRequest` struct: `ObjectLockEnabled`
- `v2api`:
  - **Feature:** New model structs: `SetDefaultRetentionPayload`, `GetCredentialsGroupResponse`, `DeleteDefaultRetentionResponse`, `DefaultRetentionResponse`, `CredentialsGroupExtended`, `ComplianceLockResponse`
  - **Feature:** New enum type `RetentionMode`
  - **Feature:** New field `ObjectLockEnabled` in `Bucket` model struct
  - **Feature:** New API client methods: `CreateComplianceLock`, `DeleteComplianceLock`, `DeleteDefaultRetention`, `GetComplianceLock`, `GetCredentialsGroup`, `GetDefaultRetention`, `SetDefaultRetention`
  - **Feature:** New method on `ApiCreateBucketRequest` struct: `ObjectLockEnabled`
- Deprecated SDK layer in root of the module:
  - **Feature:** New model structs: `SetDefaultRetentionPayload`, `GetCredentialsGroupResponse`, `DeleteDefaultRetentionResponse`, `DefaultRetentionResponse`, `CredentialsGroupExtended`, `ComplianceLockResponse`
  - **Feature:** New enum type `RetentionMode`
  - **Feature:** New field `ObjectLockEnabled` in `Bucket` model struct
  - **Feature:** New API client methods: `CreateComplianceLock`, `DeleteComplianceLock`, `DeleteDefaultRetention`, `GetComplianceLock`, `GetCredentialsGroup`, `GetDefaultRetention`, `SetDefaultRetention`
  - **Feature:** New method on `ApiCreateBucketRequest` struct: `ObjectLockEnabled`

## v1.6.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.22.0` to `v0.23.0`

## v1.6.0
- **Bugfix:** Disable strict decoding of API responses
- **Feature:** Add `AdditionalProperties` fields to model structs

## v1.5.0
- **Feature:** Introduction of multi API version support for the objectstorage SDK module. For more details please see the announcement on GitHub: https://github.com/stackitcloud/stackit-sdk-go/discussions/5062
- `v1api`: New package which can be used for communication with the objectstorage v1 API
- `v2api`: New package which can be used for communication with the objectstorage v2 API
- **Deprecation:** The contents in the root of this SDK module including the `wait` package are marked as deprecated and will be removed after 2026-09-30. Switch to the new packages for the available API versions instead.
- **Dependencies:** Bump STACKIT SDK core module from `v0.21.1` to `v0.22.0`

## v1.4.5
- Bump STACKIT SDK core module from `v0.21.0` to `v0.21.1`

## v1.4.4
- **Dependencies**: Bump `github.com/golang-jwt/jwt/v5` from `v5.3.0` to `v5.3.1`

## v1.4.3
- **Bugfix:** Correctly handle file closing for file uploads
- Bump STACKIT SDK core module from `v0.20.1` to `v0.21.0`

## v1.4.2
  - Bump STACKIT SDK core module from `v0.20.0` to `v0.20.1`

## v1.4.1
  - Bump STACKIT SDK core module from `v0.19.0` to `v0.20.0`

## v1.4.0
- **Breaking change:** Set `Expires` field in `CreateAccessKeyResponse` model to NullableString

## v1.3.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.2.2` to `v5.2.3`

## v1.3.0
- Add `required:"true"` tags to model structs

## v1.2.0 (2025-05-15)
- **Breaking change:** Introduce interfaces for `APIClient` and the request structs

## v1.1.3 (2025-05-09)
- **Feature:** Update user-agent header

## v1.1.2 (2025-04-29)
- **Bugfix:** Correctly handle empty payload in body

## v1.1.1 (2025-03-19)
- **Internal:** Backwards compatible change to generated code

## v1.1.0 (2025-02-21)
- **New:** Minimal go version is now Go 1.21

## v1.0.0 (2025-02-05)
- **Breaking Change:** The region is no longer specified within the client configuration. Instead, the region must be passed as a parameter to any region-specific request.

## v0.11.1 (2024-12-17)

- **Bugfix:** Correctly handle nullable attributes in model types

## v0.11.0 (2024-10-14)

- **Feature:** Add support for nullable models

## v0.10.0 (2024-06-14)

- **Breaking change**: Remove unused data types.

## v0.9.0 (2024-04-11)

- Set config.ContextHTTPRequest in Execute method
- Support WithMiddleware configuration option in the client
- Update `core` to [`v0.12.0`](../../core/CHANGELOG.md#v0120-2024-04-11)

## v0.8.7 (2024-04-09)

- Remove unused model data types.

## v0.8.6 (2024-02-28)

- Update `core` to [`v0.10.0`](../../core/CHANGELOG.md#v0100-2024-02-27)

## v0.8.5 (2024-02-02)

- Remove deprecation warnings
- Update `core` to `v0.7.7`. The `http.request` context is now passed in the client `Do` call.

## v0.8.4 (2024-01-24)

- **Bug fix**: `NewAPIClient` now initializes a new client instead of using `http.DefaultClient` ([#236](https://github.com/stackitcloud/stackit-sdk-go/issues/236))

## v0.8.3 (2024-01-15)

- Add license and notice files

## v0.8.2 (2024-01-09)

- Dependency updates

## v0.8.1 (2023-12-22)

- Dependency updates

## v0.8.0 (2023-12-20)

API methods, structs and waiters were renamed to have the same look and feel across all services and according to user feedback.

- Changed methods:
  - `CreateProject` renamed to `EnableService`
  - `DeleteProject` renamed to `DisableService`
  - `GetAccessKeys` renamed to `ListAccessKeys`
  - `GetBuckets` renamed to `ListBuckets`
  - `GetCredentialsGroups` renamed to `ListCredentialsGroups`
  - `GetProject` renamed to `GetServiceStatus`
- Changed structs:
  - `GetAccessKeysResponse` renamed to `ListAccessKeysResponse`
  - `GetBucketsResponse` renamed to `ListBucketsResponse`
  - `GetCredentialsGroupsResponse` renamed to `ListCredentialsGroupsResponse`
  - `GetProjectResponse` renamed to `ProjectStatus`

## v0.7.0 (2023-11-10)

- Manage your STACKIT ObjectStorage resources: `Bucket`, `AccessKey`, `CredentialGroup`
- Waiters for async operations: `CreateBucketWaitHandler`, `DeleteBucketWaitHandler`
- [Usage example](https://github.com/stackitcloud/stackit-sdk-go/tree/main/examples/objectstorage)

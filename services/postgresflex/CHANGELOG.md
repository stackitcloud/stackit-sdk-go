## v1.16.4
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v1.16.3
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v1.16.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v1.16.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v1.16.0
- **Breaking change:** Removal of deprecated compatibility layer previously found in the root of the SDK module
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.0` to `v0.27.1`

## v1.15.0
- `v3alpha1api`: Align package to latest API specification

## v1.14.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v1.14.0
- **Improvement:** Document naming constraints for the `Name` field of database model structs
- **Improvement:** Document that the `SNA` value of `InstanceNetworkAccessScope` (`network.accessScope`) is only permitted for enabled accounts; the request is rejected otherwise
- `v3alpha1api`:
  - **Improvement:** Add validation (`validate:"regexp=^[a-z_][a-z0-9_]*$"`) to `Name` field of model structs `CreateDatabaseRequestPayload`, `DatabaseRoles`, `GetDatabaseResponse`, `ListDatabase`, `UpdateDatabasePartiallyRequestPayload`, `UpdateDatabaseRequestPayload`
  - **Improvement:** Document that the `SNA` value of `InstanceNetworkAccessScope` is only permitted for enabled accounts
- `v3api`:
  - **Improvement:** Add validation (`validate:"regexp=^[a-z_][a-z0-9_]*$"`) to `Name` field of model structs `CreateDatabasePayload`, `DatabaseRoles`, `GetDatabaseResponse`, `ListDatabase`, `PartialUpdateDatabasePayload`, `UpdateDatabasePayload`
  - **Improvement:** Document that the `SNA` value of `InstanceNetworkAccessScope` is only permitted for enabled accounts
- `v3beta1api`:
  - **Improvement:** Add validation (`validate:"regexp=^[a-z_][a-z0-9_]*$"`) to `Name` field of model structs `CreateDatabasePayload`, `DatabaseRoles`, `GetDatabaseResponse`, `ListDatabase`, `PartialUpdateDatabasePayload`, `UpdateDatabasePayload`
  - **Improvement:** Document that the `SNA` value of `InstanceNetworkAccessScope` is only permitted for enabled accounts

## v1.13.0
- **Breaking Change:** Property `Class` in `CloneInstanceOverrides` and `StorageCreate` is required now
- `v1api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
- `v2api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
- `v3alpha1api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
  - **Breaking Change:** `Labels` field of `CreateInstanceRequestPayload`/`GetInstanceResponse`/`UpdateInstancePartiallyRequestPayload`/`UpdateInstanceRequestPayload` changed from `map[string]string` to `map[string]*string`
- `v3api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
  - **Breaking Change:** Property `Class` in `CloneInstanceOverrides` and `StorageCreate` is required now
  - **Breaking Change:** `Labels` field of `CreateInstancePayload`/`GetInstanceResponse`/`PartialUpdateInstancePayload`/`UpdateInstancePayload` changed from `map[string]string` to `map[string]*string`
- `v3beta1api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
  - **Breaking Change:** `Labels` field of `CreateInstancePayload`/`GetInstanceResponse`/`PartialUpdateInstancePayload`/`UpdateInstancePayload` changed from `map[string]string` to `map[string]*string`


## v1.12.0
- **Breaking Change:** The `v3api` replaces the `v2api`.
- `v3api`: **New:** New package which can be used for communication with the postgresflex v3 API
- `v2api`: **Deprecated:** `v2api` is deprecated, use instead `v3api`
- `v3beta1api`: **Deprecated:** `v3beta1api` is deprecated, use instead `v3api`

## v1.11.0
- `v3beta1api`: **New:** New package which can be used for communication with the PostgreSQL Flex v3beta1 API
- `v1api`: **Deprecated:** `v1api` is deprecated, use instead `v2api`
- `v3alpha1api`: **Deprecated:** `v3alpha1api` is deprecated, use instead `v3beta1api`

## v1.10.0
- `v3alpha1api`: Align package to latest API specification

## v1.9.0
- `v2api`: 
  - **Improvement**: Use new `WaiterHelper` struct in the PostgreSQL Flex WaitHandler
  - **Breaking change:** Change return type of `wait.ForceDeleteInstanceWaitHandler()` to `*wait.AsyncActionHandler[postgresflex.InstanceResponse]`

## v1.8.0
- **Feature:** Added `_UNKNOWN_DEFAULT_OPEN_API` fallback value to all enums to handle unknown API values gracefully.

## v1.7.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.25.0` to `v0.26.0`

## v1.7.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.1` to `v0.25.0`

## v1.7.0
- Minimal go version is now Go 1.25

## v1.6.3
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.0` to `v0.24.1`

## v1.6.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.23.0` to `v0.24.0`

## v1.6.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.22.0` to `v0.23.0`

## v1.6.0
- **Bugfix:** Disable strict decoding of API responses
- **Feature:** Add `AdditionalProperties` fields to model structs

## v1.5.0
- `v3alpha1api`: Align package to latest API specification

## v1.4.0
- **Feature:** Introduction of multi API version support for the postgresflex SDK module. For more details please see the announcement on GitHub: https://github.com/stackitcloud/stackit-sdk-go/discussions/5062
- `v1api`: New package which can be used for communication with the postgresflex v1 API
- `v2api`: New package which can be used for communication with the postgresflex v1 API
- `v3alpha1api`: New package which can be used for communication with the postgresflex v3 alpha1 API
- **Deprecation:** The contents in the root of this SDK module including the `wait` package are marked as deprecated and will be removed after 2026-09-30. Switch to the new packages for the available API versions instead.
- **Dependencies:** Bump STACKIT SDK core module from `v0.21.1` to `v0.22.0`

## v1.3.5
- Bump STACKIT SDK core module from `v0.21.0` to `v0.21.1`

## v1.3.4
- **Dependencies**: Bump `github.com/golang-jwt/jwt/v5` from `v5.3.0` to `v5.3.1`

## v1.3.3
- **Bugfix:** Correctly handle file closing for file uploads
- Bump STACKIT SDK core module from `v0.20.1` to `v0.21.0`

## v1.3.2
  - Bump STACKIT SDK core module from `v0.20.0` to `v0.20.1`

## v1.3.1
  - Bump STACKIT SDK core module from `v0.19.0` to `v0.20.0`

## v1.3.0
- **Breaking Change:** The attribute type for `PartialUpdateInstancePayload` and `UpdateInstancePayload` changed from `Storage` to `StorageUpdate`.
- **Deprecation:** `StorageUpdate`: updating the performance class field is not possible.

## v1.2.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.2.2` to `v5.2.3`

## v1.2.0
- Add `required:"true"` tags to model structs

## v1.1.0 (2025-05-15)
- **Breaking change:** Introduce interfaces for `APIClient` and the request structs

## v1.0.4 (2025-05-09)
- **Feature:** Update user-agent header

## v1.0.3 (2025-04-29)
- **Bugfix:** Correctly handle empty payload in body

## v1.0.2 (2025-03-19)
- **Internal:** Backwards compatible change to generated code

## v1.0.1 (2025-03-12)
- **Bugfix:** `DeleteUserWaitHandler` is now also using the region as parameter.

## v1.0.0 (2025-02-24)
- **Breaking Change:** The region is no longer specified within the client configuration. Instead, the region must be passed as a parameter to any region-specific request.

## v0.18.0 (2025-02-21)
- **New:** Minimal go version is now Go 1.21

## v0.17.0 (2025-01-20)
- **Breaking change**: Delete endpoint made private.

## v0.16.1 (2024-12-19)
- **Bugfix:** Correctly handle nullable attributes in model types

## v0.16.0 (2024-10-14)

- **Feature:** Add support for nullable models

## v0.15.0 (2024-06-28)

- **Feature**: New API methods `CreateDatabase`, `DeleteDatabase`, `ListDatabase`, `ListDatabaseParameters` to manage PostgreSQL Flex databases
- **Feature**: New API method `UpdateInstance` to update the instance
- **Feature**: New API method `ListMetrics` to list metrics of an instance
- **Feature**: New API method `DisableService` to terminate the whole project

## v0.14.0 (2024-05-22)

- **Breaking change**: Remove unused model data types.

## v0.13.0 (2024-04-11)

- Set config.ContextHTTPRequest in Execute method
- Support WithMiddleware configuration option in the client
- Update `core` to [`v0.12.0`](../../core/CHANGELOG.md#v0120-2024-04-11)

## v0.12.0 (2024-04-03)

- **Improvement**: Update `DeleteInstanceWaitHandler` to support new deletion method.
- **Feature**: New waiter `ForceDeleteInstanceWaitHandler` for async operation `ForceDeleteInstance`

## v0.11.0 (2024-04-02)

- **Feature**: New API method `ForceDeleteInstance` that forces the deletion of a delayed deleted instance

## v0.10.0 (2024-03-08)

- **Feature**: New API method `CloneInstance` to clone the instance

## v0.9.2 (2024-02-28)

- Update `core` to [`v0.10.0`](../../core/CHANGELOG.md#v0100-2024-02-27)

## v0.9.1 (2024-02-06)

- **Bug fix**: Fix `CreateInstanceWaitHandler` failing when instance isn't shown right after creation request

## v0.9.0 (2024-02-05)

- **Feature**: New API method `UpdateUser` to update user
- **Feature**: New API method `PartialUpdateUser` to patch update user
- **Feature**: New API method `ResetUser` to reset a user's password

## v0.8.5 (2024-02-02)

- **Improvement**: Required fields in `CreateInstancePayload` and `UpdateBackupSchedulePayload` are now labelled as such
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
  - `GetBackups` renamed to `ListBackups`
  - `GetFlavors` renamed to `ListFlavors`
  - `GetInstances` renamed to `ListInstances`
  - `GetStorages` renamed to `ListStorages`
  - `GetUsers` renamed to `ListUsers`
  - `GetVersions` renamed to `ListVersions`
  - `UpdateInstance` renamed to `PartialUpdateInstance`
- Changed structs:
  - `BackupResponse` renamed to `GetBackupResponse`
  - `BackupsResponse` renamed to `ListBackupsResponse`
  - `FlavorsResponse` renamed to `ListFlavorsResponse`
  - `GetUsersResponse` renamed to `ListUsersResponse`
  - `InstanceAcl` renamed to `ACL`
  - `InstanceBackup` renamed to `Backup`
  - `InstanceError` renamed to `Error`
  - `InstanceFlavor` renamed to `Flavor`
  - `InstanceListUser` renamed to `ListUsersResponseItem`
  - `InstanceResetUserResponse` renamed to `ResetUserResponse`
  - `InstanceSingleInstance` renamed to `Instance`
  - `InstanceStorage` renamed to `Storage`
  - `InstanceStorageRange` renamed to `StorageRange`
  - `InstanceUser` renamed to `User`
  - `InstancesResponse` renamed to `ListInstancesResponse`
  - `StoragesResponse` renamed to `ListStoragesResponse`
  - `UpdateInstancePayload` renamed to `PartialUpdateInstancePayload`
  - `UpdateInstanceResponse` renamed to `PartialUpdateInstanceResponse`
  - `UserResponse` renamed to `GetUserResponse`
  - `UsersResponse` renamed to `ListUsersResponse`
  - `VersionsResponse` renamed to `ListVersionsResponse`
    Changed waiters:
  - `UpdateInstanceWaitHandler` renamed to `PartialUpdateInstanceWaitHandler`

## v0.7.0 (2023-11-10)

- Manage your STACKIT PostgreSQL Flex resources: `Instance`, `Versions`, `Flavors`, `User`, `Storages`
- Waiters for async operations: `CreateInstanceWaitHandler`, `UpdateInstanceWaitHandler`, `DeleteInstanceWaitHandler`, `DeleteUserWaitHandler`
- [Usage example](https://github.com/stackitcloud/stackit-sdk-go/tree/main/examples/postgresflex)

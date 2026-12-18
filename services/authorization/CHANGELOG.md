## v0.17.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v0.17.0
- Update regex of `ResourceType` field in model structs `AddCustomRoleResponse`, `AddMembersPayload`, `GetRoleResponse`, `ListMembersResponse`, `MembersResponse`, `RemoveMembersPayload`, `RolesResponse`, `UpdateRoleResponse`, `UserMembership`, `UserPermission`

## v0.16.3
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v0.16.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v0.16.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v0.16.0
- **Breaking change:** Removal of deprecated compatibility layer previously found in the root of the SDK module

## v0.15.5
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.0` to `v0.27.1`

## v0.15.4
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v0.15.3
- `v2api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
  - **Fix:** Escape regex in validate tags of model structs correctly

## v0.15.2
- **Dependencies:** Bump STACKIT SDK core module to `v0.26.0`

## v0.15.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.1` to `v0.25.0`

## v0.15.0
- Minimal go version is now Go 1.25

## v0.14.3
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.0` to `v0.24.1`

## v0.14.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.23.0` to `v0.24.0`

## v0.14.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.22.0` to `v0.23.0`

## v0.14.0
- **Bugfix:** Disable strict decoding of API responses
- **Feature:** Add `AdditionalProperties` fields to model structs

## v0.13.0
- **Feature:** Introduction of multi API version support for the authorization SDK module. For more details please see the announcement on GitHub: https://github.com/stackitcloud/stackit-sdk-go/discussions/5062
- `v2api`: New package which should be used for communication with the STACKIT authorization API in the future
- **Deprecation:** The contents in the root of this SDK module including the `wait` package are marked as deprecated and will be removed after 2026-09-30. Switch to the new `v2api` package instead.
- **Dependencies:** Bump STACKIT SDK core module from `v0.21.1` to `v0.22.0`

## v0.12.0
- **Breaking change:** removed operation `GetAssignableSubjects` and related models `AssignableSubject`, `ListAssignableSubjectsResponse`

## v0.11.3
- Bump STACKIT SDK core module from `v0.21.0` to `v0.21.1`

## v0.11.2
- **Dependencies**: Bump `github.com/golang-jwt/jwt/v5` from `v5.3.0` to `v5.3.1`

## v0.11.1
- **Bugfix:** Correctly handle file closing for file uploads
- Bump STACKIT SDK core module from `v0.20.1` to `v0.21.0`

## v0.11.0
- **Feature:** Add new methods for managing roles: `AddRole`, `DeleteRole`, `GetRole`, `UpdateRole`

## v0.10.1
- Bump STACKIT SDK core module from `v0.20.0` to `v0.20.1`

## v0.10.0
- Add `Etag` field to `Role` model struct

## v0.9.1
- Bump STACKIT SDK core module from `v0.19.0` to `v0.20.0`

## v0.9.0
- **Feature:** Add support for assignable subjects

## v0.8.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.2.2` to `v5.2.3`

## v0.8.0
- Add `required:"true"` tags to model structs

## v0.7.0 (2025-05-15)
- **Breaking change:** Introduce interfaces for `APIClient` and the request structs

## v0.6.3 (2025-05-09)
- **Feature:** Update user-agent header

## v0.6.2 (2025-04-29)
- **Bugfix:** Correctly handle empty payload in body

## v0.6.1 (2025-03-19)
- **Internal:** Backwards compatible change to generated code

## v0.6.0 (2025-02-21)
- **New:** Minimal go version is now Go 1.21

## v0.5.1 (2025-01-17)

- **Bugfix:** Revert back to global URL configuration 

## v0.5.0 (2025-01-09)

- Add support for regions in `APIClient`

## v0.4.1 (2024-12-17)

- **Bugfix:** Correctly handle nullable attributes in model types

## v0.4.0 (2024-10-14)

- **Feature:** Add support for nullable models
- **Feature:** New method `ListUserPermissions`

## v0.3.0 (2024-05-22)

- **Feature:** `Role` has a new field `Id`

## v0.2.0 (2024-04-11)

- Set config.ContextHTTPRequest in Execute method
- Support WithMiddleware configuration option in the client
- Update `core` to [`v0.12.0`](../../core/CHANGELOG.md#v0120-2024-04-11)

## v0.1.2 (2024-04-09)

- Removed unused model data types.

## v0.1.1 (2024-02-28)

- Update `core` to [`v0.10.0`](../../core/CHANGELOG.md#v0100-2024-02-27)

## v0.1.0 (2024-02-07)

First release.

This module offers the same functionalities as `membership` (release v0.4.0).

## v0.28.4
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v0.28.3
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v0.28.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v0.28.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v0.28.0
- `v0api`:
  - Update regex of the `Name` field in the model structs `CreateFolderPayload`, `CreateProjectPayload`, `PartialUpdateFolderPayload`, `PartialUpdateOrganizationPayload`, `PartialUpdateProjectPayload`
  - **Feature:** The `Members` field is now optional (previously required) in the `CreateProjectPayload` model struct

## v0.27.0
- **Breaking change:** Removal of deprecated compatibility layer previously found in the root of the SDK module

## v0.26.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.0` to `v0.27.1`
- `v0api`: 
  - Updated the godoc comments of the `Labels` fields in the model structs
- Deprecated SDK layer in root of the module:
  - Updated the godoc comments of the `Labels` fields in the model structs

## v0.26.0
- `v0api`: 
  - Updated the godoc comments of the API client methods
  - **Breaking change:** Removal of unused model struct `ContainerSearchResult`
  - **Breaking change:** Removal of unused enum type `ContainerSearchResultContainerType` with enum constants `CONTAINERSEARCHRESULTCONTAINERTYPE_PROJECT` and `CONTAINERSEARCHRESULTCONTAINERTYPE_FOLDER`
- Deprecated SDK layer in root of the module:
  - Updated the godoc comments of the API client methods
  - **Breaking change:** Removal of unused model struct `ContainerSearchResult`
  - **Breaking change:** Removal of unused enum type `ContainerSearchResultContainerType` with enum constants `CONTAINERSEARCHRESULTCONTAINER_TYPE_PROJECT` and `CONTAINERSEARCHRESULTCONTAINER_TYPE_FOLDER`

## v0.25.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v0.25.0
- `v0api`: 
  - **Breaking change:** Labels are nullable now, therefore the `Labels` field in the `PartialUpdateFolderPayload`, `PartialUpdateOrganizationPayload` and `PartialUpdateProjectPayload` struct changed from `*map[string]string` to `*map[string]*string`

## v0.24.2
- `v0api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
  - **Fix:** Escape regex in validate tags of model structs correctly
  - Update description of the `Labels` field in model structs

## v0.24.1
- Update description of the `Labels` field in model structs

## v0.24.0
- **Feature:** Introduce enums for various attributes

## v0.23.0
- **Feature:** Added `_UNKNOWN_DEFAULT_OPEN_API` fallback value to all enums to handle unknown API values gracefully.

## v0.22.2
- **Dependencies:** Bump STACKIT SDK core module to `v0.26.0`

## v0.22.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.1` to `v0.25.0`

## v0.22.0
- Minimal go version is now Go 1.25

## v0.21.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.0` to `v0.24.1`

## v0.21.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.23.0` to `v0.24.0`

## v0.21.0
- `v0api`
  - **Improvement**: Use new `WaiterHelper` struct in the DNS WaitHandler
  - **Breaking change:** Change return type of `wait.DeleteProjectWaitHandler()` to `*wait.AsyncActionHandler[resourcemanager.GetProjectResponse]`

## v0.20.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.22.0` to `v0.23.0`

## v0.20.0
- **Bugfix:** Disable strict decoding of API responses
- **Feature:** Add `AdditionalProperties` fields to model structs

## v0.19.0
- **Feature:** Introduction of multi API version support for the resourcemanager SDK module. For more details please see the announcement on GitHub: https://github.com/stackitcloud/stackit-sdk-go/discussions/5062
- `v0api`: New package which should be used for communication with the STACKIT Resourcemanager API in the future
- **Deprecation:** The contents in the root of this SDK module including the `wait` package are marked as deprecated and will be removed after 2026-09-30. Switch to the new `v0api` package instead.
- **Dependencies:** Bump STACKIT SDK core module from `v0.21.1` to `v0.22.0`
- **Breaking Change:** Removal of deprecated constants `ActiveState` and `CreatingState` in `wait` package

## v0.18.5
- Bump STACKIT SDK core module from `v0.21.0` to `v0.21.1`

## v0.18.4
- **Dependencies**: Bump `github.com/golang-jwt/jwt/v5` from `v5.3.0` to `v5.3.1`

## v0.18.3
- **Bugfix:** Correctly handle file closing for file uploads
- Bump STACKIT SDK core module from `v0.20.1` to `v0.21.0`

## v0.18.2
  - Bump STACKIT SDK core module from `v0.20.0` to `v0.20.1`

## v0.18.1
  - Bump STACKIT SDK core module from `v0.19.0` to `v0.20.0`

## v0.18.0
  - **Feature:** Add new model `ContainerSearchResult`

## v0.17.1
  - **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.2.2` to `v5.2.3`

## v0.17.0
- Add `required:"true"` tags to model structs

## v0.16.0 (2025-06-04)
- **Feature:** Delete Organization labels using the new method `DeleteOrganizationLabels`
- **Feature:** Delete Project labels using the new method `DeleteProjectLabels`
- **Feature:** List folders using the new method `ListFolders`
- **Feature:** Partial Update Organization using the new method `PartialUpdateOrganization`

## v0.15.1 (2025-06-04)
- **Bugfix:** Adjusted `UnmarshalJSON` function to use enum types and added tests for enums

## v0.15.0 (2025-05-15)
- **Breaking change:** Introduce interfaces for `APIClient` and the request structs

## v0.14.0 (2025-05-14)
- **Breaking change:** Introduce typed enum constants for status attributes
- **Breaking change:** Fields `ContainerParentId` and `ParentId` are no longer required

## v0.13.3 (2025-05-09)
- **Feature:** Update user-agent header

## v0.13.2 (2025-05-02)
- **Feature:**
  - Added API calls for folder management
  
## v0.13.1 (2025-03-19)
- **Internal:** Backwards compatible change to generated code

## v0.13.0 (2025-02-21)
- **New:** Minimal go version is now Go 1.21

## v0.12.0 (2025-01-31)

- **Breaking Change**: Remove the methods `BffGetContainersOfAFolder` and `BffGetContainersOfAnOrganization`

## v0.11.1 (2024-12-17)

- **Bugfix:** Correctly handle nullable attributes in model types

## v0.11.0 (2024-10-21)
- **Feature:** Get containers of a folder using the new method `BffGetContainersOfAFolder`
- **Feature:** Get containers of an organization using the new method `BffGetContainersOfAnOrganization`

## v0.10.0 (2024-10-14)

- **Feature:** Add support for nullable models

## v0.9.0 (2024-06-14)

- **Breaking Change**: Rename data types for uniformity
  - `ProjectResponse` -> `Project`
  - `ProjectResponseWithParents` -> `GetProjectResponse`
  - `AllProjectsResponse` -> `ListProjectsResponse`
- **Breaking Change**: Delete unused data types
- **Feature**: New methods `GetOrganization` and `ListOrganizations`
- Updated examples

## v0.8.0 (2024-04-11)

- Set config.ContextHTTPRequest in Execute method
- Support WithMiddleware configuration option in the client
- Update `core` to [`v0.12.0`](../../core/CHANGELOG.md#v0120-2024-04-11)

## v0.7.7 (2024-02-28)

- Update `core` to [`v0.10.0`](../../core/CHANGELOG.md#v0100-2024-02-27)

## v0.7.6 (2024-02-02)

- Update `core` to `v0.7.7`. The `http.request` context is now passed in the client `Do` call.

## v0.7.5 (2024-01-24)

- **Bug fix**: `NewAPIClient` now initializes a new client instead of using `http.DefaultClient` ([#236](https://github.com/stackitcloud/stackit-sdk-go/issues/236))

## v0.7.4 (2024-01-15)

- Add license and notice files

## v0.7.3 (2024-01-09)

- Dependency updates

## v0.7.2 (2024-01-02)

- **Bugfix** Fixed slice parameter value formatting. This fixed the bug where providing `ContainerIds` as a query parameter never returned a valid result.

## v0.7.1 (2023-12-22)

- Dependency updates

## v0.7.0 (2023-12-20)

API methods, structs and waiters were renamed to have the same look and feel across all services and according to user feedback.

- Changed methods:
  - `GetProjects` renamed to `ListProjects`
  - `UpdateProject` renamed to `PartialUpdateProject`
- Changed structs:
  - `UpdateResourcePayload` renamed to `PartialUpdateResourcePayload`

## v0.6.0 (2023-11-10)

- Manage your STACKIT projects
- Waiters for async operations: `CreateProjectWaitHandler`, `DeleteProjectWaitHandler`
- [Usage example](https://github.com/stackitcloud/stackit-sdk-go/tree/main/examples/resourcemanager)

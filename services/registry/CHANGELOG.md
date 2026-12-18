## v0.3.4
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v0.3.3
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v0.3.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v0.3.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v0.3.0
- **Bugfix:** Waiter `DeleteArtifactoryWaitHandler` allow hard delete on ERROR state
- **Feature:** Add `ErrorDescription` information to `CreateArtifactoryWaitHandler` and `UpdateArtifactoryWaitHandler`

## v0.2.0
- `v1api`:
  - **Feature:** Add `ErrorDescription` field to `Artifactory` which describes the reason for the error state

## v0.1.0
- **New:** SDK module for STACKIT Container Registry service.
- `v1`: New package which can be used for communication with the registry v1 API

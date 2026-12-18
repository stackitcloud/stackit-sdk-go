## v0.8.4
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v0.8.3
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v0.8.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v0.8.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v0.8.0
- `v1betaapi`:
  - **Breaking Change:** Switch from regional to global API server URL

## v0.7.0
- `v1betaapi`:
  - **Feature:** Add field `Acl` to models `CreateDremioInstancePayload`, `DremioResponse` and `UpdateDremioInstancePayload`
  - **Breaking Change:** `NewDremioResponse` constructor now requires an `acl` parameter

## v0.6.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v0.6.0
-`v1betaapi`:
  - **Feature**: Added wait handlers

## v0.5.1
- `v1alphaapi`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
- `v1betaapi`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)

## v0.5.0
- `v1betaapi`: New package which can be used for communication with the STACKIT dremio v1 beta API

## v0.4.0
- `v1alphaapi`: Align package to latest API specification

## v0.3.0
- **Feature:** Introduce enums for various attributes

## v0.2.0
- **Breaking change**: move waiters from `v1alphaapi/wait/wait` to `v1alphaapi/wait`

## v0.1.0

- Manage your STACKIT Dremio resources: `DremioInstance`, `DremioUser`
- Waiters for async operations: `CreateDremioInstanceWaitHandler`, `UpdateDremioInstanceWaitHandler`, `DeleteDremioInstanceWaitHandler`, `CreateDremioUserWaitHandler`, `UpdateDremioUserWaitHandler`, `DeleteDremioUserWaitHandler`
- [Usage example](https://github.com/stackitcloud/stackit-sdk-go/tree/main/examples/dremio)

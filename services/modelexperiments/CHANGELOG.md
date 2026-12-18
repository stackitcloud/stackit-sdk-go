## v0.3.6
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v0.3.5
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v0.3.4
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v0.3.3
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v0.3.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.0` to `v0.27.1`

## v0.3.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v0.3.0
- `v1api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
  - **Fix:** Escape regex in validate tags of model structs correctly
  - **Breaking Change:** `Labels` field of `PartialUpdateInstancePayload`/`PartialUpdateInstanceTokenPayload` changed from `map[string]string` to `map[string]*string`

## v0.2.0
- **New**: STACKIT Model Experiments module wait handler added.

## v0.1.0
- **New**: API for STACKIT modelexperiments
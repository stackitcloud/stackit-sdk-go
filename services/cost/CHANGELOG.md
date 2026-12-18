## v0.5.7
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v0.5.6
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v0.5.5
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v0.5.4
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v0.5.3
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.0` to `v0.27.1`

## v0.5.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v0.5.1
- `v3api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)

## v0.5.0
- **Feature:** Add field `TotalQuantityDecimal` to `DetailedServiceCost` model struct
- **Feature:** Add field `QuantityDecimal` to `ReportData` model struct

## v0.4.0
- **Feature:** Introduce enums for various attributes

## v0.3.2
- **Dependencies:** Bump STACKIT SDK core module to `v0.26.0`

## v0.3.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.1` to `v0.25.0`

## v0.3.0
- Minimal go version is now Go 1.25

## v0.2.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.0` to `v0.24.1`

## v0.2.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.23.0` to `v0.24.0`

## v0.2.0
- **Improvement:** Introduce new more specific error models `AuthErrorResponse` and `ErrorResponse`

## v0.1.0
- **New**: STACKIT Cost module can be used to retrieve STACKIT cost information

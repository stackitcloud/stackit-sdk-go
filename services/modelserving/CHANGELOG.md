## v0.14.4
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v0.14.3
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v0.14.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v0.14.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v0.14.0
- **Breaking change:** Removal of deprecated compatibility layer previously found in the root of the SDK module

## v0.13.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.0` to `v0.27.1`

## v0.13.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v0.13.0
- `v1api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
  - **Fix:** Escape regex in validate tags of model structs correctly
  - **Breaking Change:** `Labels` field of `PartialUpdateTokenPayload` changed from `map[string]string` to `map[string]*string`

## v0.12.0
- **Feature:** Add label support for tokens

## v0.11.0
- **Feature:** Introduce enums for various attributes

## v0.10.0
- **Improvement:** Use new WaiterHelper for modelserving waiters

## v0.9.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.25.0` to `v0.26.0`

## v0.9.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.1` to `v0.25.0`

## v0.9.0
- Minimal go version is now Go 1.25

## v0.8.3
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.0` to `v0.24.1`

## v0.8.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.23.0` to `v0.24.0`

## v0.8.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.22.0` to `v0.23.0`

## v0.8.0
- **Bugfix:** Disable strict decoding of API responses
- **Feature:** Add `AdditionalProperties` fields to model structs

## v0.7.0
- **Feature:** Introduction of multi API version support for the modelserving SDK module. For more details please see the announcement on GitHub: https://github.com/stackitcloud/stackit-sdk-go/discussions/5062
- `v1api`: New package which should be used for communication with the STACKIT modelserving API in the future
- **Deprecation:** The contents in the root of this SDK module including the `wait` package are marked as deprecated and will be removed after 2026-09-30. Switch to the new `v1api` package instead.
- **Dependencies:** Bump STACKIT SDK core module from `v0.21.1` to `v0.22.0`

## v0.6.5
- Bump STACKIT SDK core module from `v0.21.0` to `v0.21.1`

## v0.6.4
- **Dependencies**: Bump `github.com/golang-jwt/jwt/v5` from `v5.3.0` to `v5.3.1`

## v0.6.3
- **Bugfix:** Correctly handle file closing for file uploads
- Bump STACKIT SDK core module from `v0.20.1` to `v0.21.0`

## v0.6.2
  - Bump STACKIT SDK core module from `v0.20.0` to `v0.20.1`

## v0.6.1
  - Bump STACKIT SDK core module from `v0.19.0` to `v0.20.0`

## v0.6.0
- **Feature:** New enum values `MODELTYPE_AUDIO` and `MODELTYPE_IMAGE` for `ModelTypes` enum
- **Breaking Change:** Renaming of `ChatModelDetailsBits` enum fields
    - `CHATMODELDETAILSBITS_1Bit` -> `CHATMODELDETAILSBITS_ONE_BIT`
    - `CHATMODELDETAILSBITS_2Bits` -> `CHATMODELDETAILSBITS_TWO_BITS`
    - `CHATMODELDETAILSBITS_4Bits` -> `CHATMODELDETAILSBITS_FOUR_BITS`
    - `CHATMODELDETAILSBITS_8Bits` -> `CHATMODELDETAILSBITS_EIGHT_BITS`
    - `CHATMODELDETAILSBITS_16Bits` -> `CHATMODELDETAILSBITS_SIXTEEN_BITS`

## v0.5.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.2.2` to `v5.2.3`

## v0.5.0
- Add `required:"true"` tags to model structs

## v0.4.1 (2025-06-04)
- **Bugfix:** Adjusted `UnmarshalJSON` function to use enum types and added tests for enums

## v0.4.0 (2025-05-15)
- **Breaking change:** Introduce interfaces for `APIClient` and the request structs

## v0.3.0 (2025-05-14)
- **Breaking change:** Introduce typed enum constants for status attributes

## v0.2.3 (2025-05-09)
- **Feature:** Update user-agent header

## v0.2.2 (2025-05-02)
- **Feature:** Improved nil-safety

## v0.2.1 (2025-03-19)
- **Internal:** Backwards compatible change to generated code

## v0.2.0 (2025-03-14)

- **New**: STACKIT Model Serving module wait handler added.

## v0.1.0 (2025-02-25)

- **New**: STACKIT Model Serving module can be used to manage the STACKIT Model Serving.

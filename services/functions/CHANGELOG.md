## v0.2.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v0.2.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v0.2.0
- Package `v1alphaapi`:
  - **Feature**: New `MaxScale` field in `ResourceLimits` model to configure the maximum number of running instances
  - **Breaking Change**: Renamed API method `CreateFunctionRevision` to `CreateRevision` (including request type `ApiCreateFunctionRevisionRequest` to `ApiCreateRevisionRequest`)
  - **Breaking Change**: Renamed models `CreateFunctionRevisionPayload` to `CreateRevisionPayload` and `CreateFunctionRevisionPayloadState` to `CreateRevisionPayloadState`

## v0.1.0
- Package `v1alphaapi`:
  - **Feature**: initial release

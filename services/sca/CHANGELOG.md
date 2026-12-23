## v0.5.2
- `v1betaapi`:
    - **Feature:** Add waiters and examples to v1beta

## v0.5.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v0.5.0
- `v1betaapi`:
  - **Feature:** Add new method `DeleteEnvironment` to delete an environment
  - **Feature:** Add optional field `IsImagePrivate` to `Container` model to indicate if the image is stored in a private registry

## v0.4.3
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v0.4.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v0.4.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v0.4.0
- `v1betaapi`: Align package to latest API specification

## v0.3.0
- `v1alphaapi`: Align package to latest API specification

## v0.2.1
- `v1alphaapi`:
  - **Bugfix:** Handle application failed status in create and update waiters.
  - **Bugfix:** Handle application none status in create and updated waiters.

## v0.2.0
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.0` to `v0.27.1`
- `v1alphaapi`:
  - **Breaking Change:** Field `Network` in `Application` and `CreateApplicationPayload` models is now optional and changed from `Network` to `*Network` (constructors `NewApplication` and `NewCreateApplicationPayload` no longer take the `network` argument)
  - **Breaking Change:** Field `PublicIngress` in `Network` model is now optional and changed from `bool` to `*bool` (constructor `NewNetwork` no longer takes the `publicIngress` argument)
  - **Feature:** New model struct `EnvironmentStatus`
  - **Feature:** Add `Status` field to `Environment` and `CreateEnvironmentPayload` models
  - **Feature:** Add `InternalUrl` field to `ApplicationSummary` and `RuntimeStatus` models
  - **Feature:** Add `InternalPort` field to `Network` model

## v0.1.0
- **New:** SDK module for STACKIT Container Applications (SCA) service.
- `v1alphaapi`: New package which can be used for communication with the sca v1 alpha API

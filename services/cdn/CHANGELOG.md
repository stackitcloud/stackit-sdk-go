## v1.24.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v1.24.0
- `v1api`:
  - **Feature:** Add `CreateWafCustomRule`, `GetWafCustomRule`, `ListWafCustomRules`, `PatchWafCustomRule` and `DeleteWafCustomRule` to manage a project's custom WAF rules
  - **Feature:** Add `WAF_CUSTOM_RULES_OUT_OF_QUOTA` to `StatusErrorKey`
  - **Improvement:** Document how to use individual rule UUIDs from the read-only `@custom` collection to configure custom rules on Premium WAF distributions

## v1.23.2
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v1.23.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v1.23.0
- `v1api`:
  - **Feature:** Add fields `Custom404ErrorResponse` and `DefaultRootObject` to models `Config`, `ConfigPatch` and `CreateDistributionPayload`

## v1.22.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v1.22.0
- **Breaking change**: Removal of deprecated compatibility layer previously found in the root of the SDK module

## v1.21.0
- `v1api`:
  - **Feature:** Add field `CacheConfig` to models `Config`, `ConfigPatch` and `CreateDistributionPayload`
  - **Feature:** New models `CacheConfig`, `CacheConfigCreate`, `CacheConfigPatch`
  - **Feature:** Add support for OTLP log sinks: `ConfigLogSink`, `ConfigPatchLogSink` and `CreateDistributionPayloadLogSink` now support `OtlpLogSink`
  - **Feature:** New OTLP models `OtlpLogSink`, `OtlpLogSinkCreate`, `OtlpLogSinkPatch`, `OtlpLogSinkBasicCredentials`, `OtlpLogSinkBearerCredentials`, `OtlpLogSinkCreateCredentials`, `OtlpLogSinkPatchCredentials`
  - **Breaking Change:** `NewConfig` constructor now requires a `cacheConfig` parameter
- Deprecated SDK layer in root of the module:
  - **Feature:** Add field `CacheConfig` to models `Config`, `ConfigPatch` and `CreateDistributionPayload`
  - **Feature:** New models `CacheConfig`, `CacheConfigCreate`, `CacheConfigPatch`
  - **Feature:** Add support for OTLP log sinks: `ConfigLogSink`, `ConfigPatchLogSink` and `CreateDistributionPayloadLogSink` now support `OtlpLogSink`
  - **Feature:** New OTLP models `OtlpLogSink`, `OtlpLogSinkCreate`, `OtlpLogSinkPatch`, `OtlpLogSinkBasicCredentials`, `OtlpLogSinkBearerCredentials`, `OtlpLogSinkCreateCredentials`, `OtlpLogSinkPatchCredentials`
  - **Breaking Change:** `NewConfig` constructor now requires a `cacheConfig` parameter
- **Breaking Change:** Removed deprecated packages `v1betaapi` and `v1beta2api`

## v1.20.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v1.20.0
- `v1api`:
  - **Feature:** Add field `Labels` to models `Config`, `ConfigPatch` and `CreateDistributionPayload`
  - **Breaking Change:** `LogSink` fields changed to new polymorphic wrapper types: `ConfigLogSink`, `ConfigPatchLogSink`, `CreateDistributionPayloadLogSink`
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
- `v1betaapi`:
  - **Breaking Change:** `Backend` and `LogSink` fields changed to new polymorphic wrapper types: `ConfigBackend`, `ConfigPatchBackend`, `ConfigLogSink`, `ConfigPatchLogSink`
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
  - **Fix:** Escape regex in validate tags of model structs correctly
- `v1beta2api`:
  - **Breaking Change:** `LogSink` fields changed to new polymorphic wrapper types: `ConfigLogSink`, `ConfigPatchLogSink`
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
- Deprecated SDK layer in root of the module:
  - **Feature:** Add field `Labels` to models `Config`, `ConfigPatch` and `CreateDistributionPayload`

## v1.19.0
- `v1api`:
  - **Improvement**: Represent available types of `HttpBackend`, `BucketBackend` and `LokiLogSink` with explicit enums instead of strings
  - **Improvement**: Add documentation to various attributes
- Deprecated SDK layer in root of the module:
  - **Improvement**: Represent available types of `HttpBackend`, `BucketBackend` and `LokiLogSink` with explicit enums instead of strings
  - **Improvement**: Add documentation to various attributes

## v1.18.0
- `v1beta2api`: v1beta2api was deprecated please migrate to `v1api`

## v1.17.0
- **Feature:** Introduce enums for various attributes

## v1.16.0
- **Feature:** Added `_UNKNOWN_DEFAULT_OPEN_API` fallback value to all enums to handle unknown API values gracefully.

## v1.15.1
- **Dependencies:** Bump STACKIT SDK core module to `v0.26.0`

## v1.15.0
- `v1api`:
  - **Feature:** Add fields `ForwardHostHeader`, `StripResponseCookies` and `Tls` to model `Config`, `ConfigPatch`, `CreateDistributionPayload`
  - **Feature:** new models `TlsConfig`, `TlsConfigPatch`
- `v1betaapi`: v1betaapi was deprecated please migrate to `v1api`

## v1.14.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.1` to `v0.25.0`

## v1.14.0
- Minimal go version is now Go 1.25

## v1.13.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.0` to `v0.24.1`

## v1.13.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.23.0` to `v0.24.0`

## v1.13.0
- **Bugfix:** Disable strict decoding of API responses
- **Feature:** Add `AdditionalProperties` fields to model structs

## v1.12.0
- `v1api`: 
  - **Feature:** Add field `SkipDnsCheck` to model struct `PutCustomDomainCustomCertificate`, `GetCustomDomainCustomCertificate`
  - **Feature:** Add field `CertificateType` to model struct `Domain`
- Deprecated SDK layer in root of the module:
  - **Feature:** Add field `SkipDnsCheck` to model struct `PutCustomDomainCustomCertificate`, `GetCustomDomainCustomCertificate`
  - **Feature:** Add field `CertificateType` to model struct `Domain`

## v1.11.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.22.0` to `v0.23.0`

## v1.11.0
- **Feature:** Introduction of multi API version support for the cdn SDK module. For more details please see the announcement on GitHub: https://github.com/stackitcloud/stackit-sdk-go/discussions/5062
- `v1api`: New package which can be used for communication with the cdn v1 API
- `v1betaapi`: New package which can be used for communication with the cdn v1 beta API
- `v1beta2api`: New package which can be used for communication with the cdn v1 beta2 API
- **Deprecation:** The contents in the root of this SDK module including the `wait` package are marked as deprecated and will be removed after 2026-09-30. Switch to the new packages for the available API versions instead.
- **Dependencies:** Bump STACKIT SDK core module from `v0.21.1` to `v0.22.0`

## v1.10.0
- **Feature:** Add support for `RedirectConfig` in `Config`, `ConfigPatch` and `CreateDistributionPayload` models
  - new related models `RedirectConfig`, `RedirectRule`, `Matcher` and `MatchCondition`

## v1.9.4
- Bump STACKIT SDK core module from `v0.21.0` to `v0.21.1`

## v1.9.3
- **Dependencies**: Bump `github.com/golang-jwt/jwt/v5` from `v5.3.0` to `v5.3.1`

## v1.9.2
- **Bugfix:** Correctly handle file closing for file uploads
- Bump STACKIT SDK core module from `v0.20.1` to `v0.21.0`

## v1.9.1
- Bump STACKIT SDK core module from `v0.20.0` to `v0.20.1`

## v1.9.0
- **Feature:** Switch from `v1beta2` CDN API version to `v1` version.
- **Feature:** Add new function `GetLogsSearchFilters`
- **Feature:** Add `WafAction` method to `ApiGetLogsRequest` struct
- **Feature:** Add `Reason` field to `WafStatusRuleBlock` model struct
- **Feature:** Add fields to `WafConfig` and `WafConfigPatch` model struct:
  - `AllowedHttpMethods`
  - `AllowedHttpVersions`
  - `AllowedRequestContentTypes`
  - `DisabledRuleCollectionIds`
  - `DisabledRuleGroupIds`
  - `DisabledRuleIds`
  - `EnabledRuleCollectionIds`
  - `EnabledRuleGroupIds`
  - `EnabledRuleIds`
  - `LogOnlyRuleCollectionIds`
  - `LogOnlyRuleGroupIds`
  - `LogOnlyRuleIds`
  - `ParanoiaLevel`

## v1.8.1
- **Note: This release was formerly known as `v2.1.1` and was re-tagged, see statement below.**
- Bump STACKIT SDK core module from `v0.19.0` to `v0.20.0`

> [!IMPORTANT]
> The 3 releases, which contained the previously tagged `v2.x.x` changes, are now re-released as `v1.7.0`, `v1.8.0` and `v1.8.1`.
> We have retagged the releases as `v1.x.x` versions to avoid forcing a module path change on all consumers.
>
> **Reason:** According to [Go module conventions](https://go.dev/blog/v2-go-modules), major versions ≥2 require the module path to be updated with a `/v2` suffix (`github.com/stackitcloud/stackit-sdk-go/services/cdn`).
>
> **Impact:** By remaining at `v1`, all users can continue to import the module using the original, clean import path (`github.com/stackitcloud/stackit-sdk-go/services/cdn`) without needing to update their import statements.
>
> **Note: If you were trying to use any `v2.x.x` tag, please downgrade to `v1.7.0` or higher. There won't be any `v2.x.x` release in the near future of any STACKIT SDK module.**
>
> We apologize for any confusion caused by the `v2.x.x` tags. We have a linter in place to prevent this in the future.

## v1.8.0
- **Note: This release was formerly known as `v2.1.0` and was re-tagged, see statement above.**
- **Breaking change:** Removal of unused model structs: `GetLogsSearchFiltersResponse`, `PatchLokiLogSink`

## v1.7.0
- **Note: This release was formerly known as `v2.0.0` and was re-tagged, see statement above.**
- **Feature:** Switch from `v1beta` CDN API version to `v1beta2` version.
- **Breaking change:** Changed spelling from `WAF` to `Waf` in model struct names
  - `WAFStatusRuleBlock` -> `WafStatusRuleBlock`
  - `WAFRuleGroup` -> `WafRuleGroup`
  - `WAFRuleCollection` -> `WafRuleCollection`
  - `WAFRule` -> `WafRule`
  - `NullableListWAFCollectionsResponse` -> `NullableListWafCollectionsResponse`
- **Breaking change:** Changed spelling from model struct named `GenericJSONResponse` to `GenericJsonResponse`
- **Breaking change:** Removal of fields from model structs
  - Remove `Description` field from `ErrorDetails` model struct
  - Remove `Domain` field from `PutCustomDomainResponse` and `GetCustomDomainResponse` model structs
  - Remove `OccuredAt` field from `GetCacheInfoResponseHistoryEntry` model struct
- **Breaking change:** Renaming of fields in model structs
  - Rename `DistributionID` field to `DistributionId` in `DistributionLogsRecord` model struct
  - Rename `BlockedIPs` field to `BlockedIps` in `CreateDistributionPayload`, `ConfigPatch` and `Config` model structs
- **Breaking change:** Removal of API client methods `GetLogsSearchFilters`, `GetLogsSearchFiltersExecute`
- **Breaking change:** Removal of request structs `GetLogsSearchFiltersRequest`
- **Feature:** Add fields to model structs
  - Add `Backend` field to `CreateDistributionPayload` model struct
  - Add `BucketBackend` field to `ConfigBackend` model struct
  - Add `BucketBackendPatch` field to `ConfigPatchBackend` model struct
- **Feature:** New model structs
  - New Loki model structs: `LokiLogSinkCredentials`, `LokiLogSinkCreate`, `LokiLogSinkPatch`
  - New Backend model structs: `HttpBackendCreate`,  `BucketBackendCreate`, `BucketBackend`, `BucketBackendPatch`, `CreateDistributionPayloadBackend`
  - Other new model structs: `BucketCredentials`

## v1.6.0
- **Feature:** Add models: `DistributionWaf`, `WafConfig`, `WAFConfigPatch`, `WAFMode`, `WAFRule`, `WAFRuleCollection`, `WAFRuleGroup` and `WAFStatusRuleBlock`
- **Feature:** Add `Waf` attribute to `Config` and `Distribution`
- **Feature:** Add `WafStatus` to `DistributionRequest` and `ListWafCollections`

## v1.5.0
- **Feature:** Added Attribute `LogSink` to `ConfigPatch`
- **Feature:** Added Attribute `Geofencing` to `DistributionPayload`
- **Feature:** Added new function `GetLogsSearchFilters`

## v1.4.0
- **Feature:** Added new filter functions `DataCenterRegion`, `RequestCountryCode`, `StatusCode` and `CacheHit`
- **Feature:** Added Attribute `LogSink` and `Certificate`
- **Feature:** Added `ConfigLogSink` and `PatchLokiLogSink` functionality

## v1.3.2
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.2.2` to `v5.2.3`

## v1.3.1
- **Improvement:** Improve parsing of oneOf

## v1.3.0
- **Feature:** Add `DefaultCacheDuration` field to `Config`, `ConfigPatch`, and `CreateDistributionPayload` models
- Add `required:"true"` tags to model structs

## v1.2.1 (2025-06-04)
- **Bugfix:** Adjusted `UnmarshalJSON` function to use enum types and added tests for enums
- **Feature:** Added `Optimizer` attribute

## v1.2.0 (2025-05-15)
- **Breaking change:** Introduce interfaces for `APIClient` and the request structs

## v1.1.0 (2025-05-14)
- **Breaking change:** Introduce typed enum constants for status attributes

## v1.0.2 (2025-05-09)
- **Feature:** Update user-agent header

## v1.0.1 (2025-05-05)
- **Enhancement:** Increase waiter timeouts

## v1.0.0 (2025-05-02)
- **Feature:** Support for log management
- **Feature:** Create distribution payload has additional optional attributes for blocked countries, IPs and volume limitation
- **Feature:** Config Patch payload has additional optional attributes for blocked countries, IPs and volume limitation
- **Breaking Change:** Config has additional required attributes for blocked countries, IPs and volume limitation

## v0.3.1 (2025-04-29)
- **Bugfix:** Correctly handle empty payload in body

## v0.3.0 (2025-04-04)
- **New:** Add waiter for creation of `CustomDomain`

## v0.2.0 (2025-04-01)
- **API enhancement:** Provide waiter infrastructure

## v0.1.1 (2025-03-27)
- **Bugfix:** Removed ConfigureRegion() from API client

## v0.1.0 (2025-03-19)
- **New:** Introduce new API for content delivery

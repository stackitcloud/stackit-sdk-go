## v1.18.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v1.18.0
- `v2api`
  - **Feature:** Add `DisableConnectionReuse` to HTTP health checks
  - **Improvement:** Add a validation tag for HTTP health-check paths and clarify the STACKIT Telemetry Router requirement for viewing access logs

## v1.17.3
- **Fix:** Correct serialization of `form`-style object query parameters and ignore `nil` values in the request parameter helper

## v1.17.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v1.17.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v1.17.0
- **Feature**: Add `AccessLogs` field of type bool in `LoadBalancerOptions` model

## v1.16.0
- **Breaking change**: Removal of deprecated compatibility layer previously found in the root of the SDK module

## v1.15.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v1.15.1
- `v1api`
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
  - **Fix:** Escape regex in validate tags of model structs correctly
- `v2api`
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
  - **Fix:** Escape regex in validate tags of model structs correctly

## v1.15.0
- `v2api`
  - **Feature**: Introduce `TYPE_IP_EXHAUSTED`, `TYPE_DNS_NOT_CONFIGURED` and `TYPE_VM_PORT_NOT_CONFIGURED` errors for `LoadBalancerErrorType`
- Deprecated SDK layer in root of the module:
  - **Feature**: Introduce `TYPE_IP_EXHAUSTED`, `TYPE_DNS_NOT_CONFIGURED` and `TYPE_VM_PORT_NOT_CONFIGURED` errors for `LoadBalancerErrorType`

## v1.14.0
- **Feature:** Introduce enums for various attributes

## v1.13.0
- **Improvement:** Use new WaiterHelper for LoadBalancer waiters
- **Breaking Change:** `v2api/wait/DeleteLoadBalancerWaitHandler` now returns a `LoadBalancer` instead of `struct{}`

## v1.12.2
- **Dependencies:** Bump STACKIT SDK core module to `v0.26.0`

## v1.12.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.1` to `v0.25.0`

## v1.12.0
- Minimal go version is now Go 1.25

## v1.11.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.24.0` to `v0.24.1`

## v1.11.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.23.0` to `v0.24.0`

## v1.11.0
- Update description of `GetQuota` method
- `v1api`
  - **Deprecation:** The `v1api` is deprecated and will be removed in the future. Migrate to `v2api`

## v1.10.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.22.0` to `v0.23.0`

## v1.10.0
- **Bugfix:** Disable strict decoding of API responses
- **Feature:** Add `AdditionalProperties` fields to model structs

## v1.9.0
- **Feature:** Introduction of multi API version support for the loadbalancer SDK module. For more details please see the announcement on GitHub: https://github.com/stackitcloud/stackit-sdk-go/discussions/5062
- `v1api`: New package which can be used for communication with the loadbalancer v1 API
- `v2api`: New package which can be used for communication with the loadbalancer v2 API
- **Deprecation:** The contents in the root of this SDK module including the `wait` package are marked as deprecated and will be removed after 2026-09-30. Switch to the new packages for the available API versions instead.
- **Dependencies:** Bump STACKIT SDK core module from `v0.21.1` to `v0.22.0`

## v1.8.0
- **Feature:** Add new fields `AltPort` and `HttpHealthCheck` to `ActiveHealthCheck`

## v1.7.3
- Bump STACKIT SDK core module from `v0.21.0` to `v0.21.1`

## v1.7.2
- **Dependencies**: Bump `github.com/golang-jwt/jwt/v5` from `v5.3.0` to `v5.3.1`

## v1.7.1
- **Bugfix:** Correctly handle file closing for file uploads
- Bump STACKIT SDK core module from `v0.20.1` to `v0.21.0`

## v1.7.0
- **Feature:** Add new fields `MaxCredentials`, `UsedCredentials` and `UsedLoadBalancers` in `GetQuotaResponse` Model

## v1.6.2
- Bump STACKIT SDK core module from `v0.20.0` to `v0.20.1`

## v1.6.1
- Bump STACKIT SDK core module from `v0.19.0` to `v0.20.0`

## v1.6.0
- Add field `Labels` (type `*map[string]string`) to structs `LoadBalancer`, `CreateLoadBalancerPayload`, `UpdateLoadBalancerPayload`

## v1.5.1
  - **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.2.2` to `v5.2.3`

## v1.5.0
- **Feature:** Add new `LoadBalancerSecurityGroup` field to `CreateLoadBalancerPayload`, `LoadBalancer`, and `UpdateLoadBalancerPayload` models

## v1.4.0 (2025-06-12)
- **Feature:** Add new field `DisableTargetSecurityGroupAssignment` in `LoadBalancer` Model

## v1.3.0 (2025-06-10)
- **Feature:** Add new field `TargetSecurityGroup` in `LoadBalancer` Model

## v1.2.1 (2025-06-04)
- **Bugfix:** Adjusted `UnmarshalJSON` function to use enum types and added tests for enums

## v1.2.0 (2025-05-15)
- **Breaking change:** Introduce interfaces for `APIClient` and the request structs

## v1.1.0 (2025-05-14)
- **Breaking change:** Introduce typed enum constants for status attributes

## v1.0.3 (2025-05-09)
- **Feature:** Update user-agent header

## v1.0.2 (2025-04-29)
- **Bugfix:** Correctly handle empty payload in body

## v1.0.1 (2025-03-19)
- **Bugfix:** Corrected regional setup of client

## v1.0.0 (2025-03-14)
- **Breaking Change:** The region is no longer specified within the client configuration. Instead, the region must be passed as a parameter to any region-specific request.
- **Breaking Change:** Remove deprecated API methods `DisableService` and `EnableService`. They are no longer required because the service automatically enables and disable.
- **Breaking Change:** Remove WaitHandler `EnableServiceWaitHandler` for `EnableService`.

## v0.18.0 (2025-02-21)
- **New:** Minimal go version is now Go 1.21

## v0.17.0 (2024-10-14)

- **Feature:** Add support for nullable models

## v0.16.0 (2024-10-11)

- **Feature:** Add pagination to `ListLoadBalancers` with the new fields `pageSize` and `pageId` on `ApiListLoadBalancersRequest` and the field `NextPageId` in `ListLoadBalancersResponse`

## v0.15.0 (2024-08-08)

- **Feature:** New API method `ListPlans` to list the available service plans

## v0.14.0 (2024-07-10)

- **Improvement:** Improve default error messages.
- **Bugfix:** Fix marking of deprecated methods. Potential breaking change for users with linters that treat deprecations as errors.

## v0.13.0 (2024-06-12)

- **Feature:** `LoadBalancer`, `CreateLoadBalancerPayload` and `UpdateLoadBalancerPayload` have a new field `PlanId`

## v0.12.0 (2024-04-12)

- **Feature:** Set `config.ContextHTTPRequest` in `Execute` methods
- **Feature:** New API method `GetQuota` to get the maximum number of load balancing servers allowed for a project
- **Feature:** New API method `UpdateCredentials` to update the credentials for observability in a project

## v0.11.0 (2024-04-11)

- **Feature:** Support WithMiddleware configuration option in the client
- Update `core` to [`v0.12.0`](../../core/CHANGELOG.md#v0120-2024-04-11)

## v0.10.1 (2024-04-09)

- Remove unused model data types.

## v0.10.0 (2024-04-08)

- **Deprecation:** Mark methods `EnableService` and `DisableService` as deprecated. Enablement and disablement of the load balancer functionality is now automaticly handled by the service.

## v0.9.3 (2024-03-20)

- **Improvement**: Improve error handling in Load Balancer creation waiter, fixing timeout being exceeded for `STATUS_PENDING` status with errors. If an error is found in the `Errors` field, the waiter now returns with error.

## v0.9.2 (2024-02-28)

- Update `core` to [`v0.10.0`](../../core/CHANGELOG.md#v0100-2024-02-27)

## v0.9.1 (2024-02-02)

- Update `core` to `v0.7.7`. The `http.request` context is now passed in the client `Do` call.

## v0.9.0 (2024-01-24)

- **Feature**: Introduces Server Name Indicator (SNI) support:
  - `Listener` has a new field `ServerNameIndicators`
- **Feature**: Introduces Layer 4 Session Persistance:
  - `TargetPool` has a new field `SessionPersistence`
  - `UpdateTargetPoolPayload` has a new field `SessionPersistence`
- **Bug fix**: `NewAPIClient` now initializes a new client instead of using `http.DefaultClient` ([#236](https://github.com/stackitcloud/stackit-sdk-go/issues/236))

## v0.8.3 (2024-01-15)

- Add license and notice files

## v0.8.2 (2024-01-09)

- Dependency updates

## v0.8.1 (2023-12-22)

- Dependency updates

## v0.8.0 (2023-12-20)

API methods, structs and waiters were renamed to have the same look and feel across all services and according to user feedback.

- Changed methods:
  - `DisableLoadBalancing` renamed to `DisableService`
  - `EnableLoadBalancing` renamed to `EnableService`
  - `GetProjectStatus` renamed to `GetServiceStatus`
- Changed structs:
  - `StatusResponse` renamed to `GetServiceStatusResponse`
- Changed waiters:
  - `EnableLoadBalancingWaitHandler` renamed to `EnableServiceWaitHandler`

## v0.7.0 (2023-12-06)

- Manage your STACKIT Load Balancer resources: `LoadBalancer`, `Credentials`
- Waiters for async operations: `CreateLoadBalancerWaitHandler`, `DeleteLoadBalancerWaitHandler`, `EnableLoadBalancingWaitHandler`
- [Usage example](https://github.com/stackitcloud/stackit-sdk-go/tree/main/examples/loadbalancer)

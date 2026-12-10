module github.com/stackitcloud/stackit-sdk-go/examples/experimental

go 1.25

// This is not needed in production. This is only here to point the golangci linter to the local version instead of the last release on GitHub.
replace (
	github.com/stackitcloud/stackit-sdk-go/core v0.27.2 => ../../core
	github.com/stackitcloud/stackit-sdk-go/services/albwaf v0.13.4 => ../../services/albwaf
	github.com/stackitcloud/stackit-sdk-go/services/automation v0.1.1 => ../../services/automation
)

require (
	github.com/stackitcloud/stackit-sdk-go/core v0.27.2
	github.com/stackitcloud/stackit-sdk-go/services/albwaf v0.13.4
	github.com/stackitcloud/stackit-sdk-go/services/automation v0.1.1
)

require (
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
)

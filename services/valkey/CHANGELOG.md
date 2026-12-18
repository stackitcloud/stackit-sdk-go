## v0.4.3
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.2` to `v0.27.3`

## v0.4.2
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.1` to `v0.27.2`

## v0.4.1
- **Dependencies:** Bump `github.com/golang-jwt/jwt/v5` from `v5.3.1` to `v5.4.0`

## v0.4.0
- **Dependencies:** Bump STACKIT SDK core module from `v0.27.0` to `v0.27.1`
- `v1api`:
  - **Deprecation:** The `v1api` is deprecated and is planned to retire on 1 October 2027. Use the regional v2 api.
  - **Improvement:** `InstanceParameters.MinReplicasToWrite` doc comment now notes it should not be greater than the number of nodes

## v0.3.1
- **Dependencies:** Bump STACKIT SDK core module from `v0.26.0` to `v0.27.0`

## v0.3.0

- `v1api`:
  - **Breaking Change/Fix:** `CreateBackupExecute` return type changed from `([]CreateBackupResponseItem, error)` to `(*CreateBackupResponseItem, error)`
    The go type now correctly models the actual JSON response, this operation was broken beforehand. This aligns `v1api` with the fix already applied to `v2api` in v0.2.0.

## v0.2.0

- `v2api`:
  - **Breaking Change/Fix:** `CreateBackupExecute` return type changed from `([]CreateBackupResponseItem, error)` to `(*CreateBackupResponseItem, error)`
    The go type now correctly models the actual JSON response, this operation was broken beforehand.

## v0.1.1
- `v1api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)
- `v2api`:
  - **Fix:** Response decoding now supports `*io.Reader` and `*[]byte` target types (previously only `string`, `*os.File`, and JSON were supported)

## v0.1.0

- New service `valkey`:
  Valkey is a fork of redis under the Linux Foundation. The API in this SDK is mostly compatible with v1.2.0 of the
  `redis` service. Differences as follows:
  - no unversioned legacy SDK, just `v1api` and `v2api`
  - removal of deprecated `TLS` related attributes and models on model `Instance`
  - new attributes: `MinReplicasToWrite` and `ReplBacklogSize` on model `Instance`
- `v1api`
    - `valkey/v1api` changed the return type of the `ListBackups` operation from `*ListBackupsResponse` to `[]Backup`
      when compared to `redis/v1api`. This change was only done for `redis/v2api`.
    - `wait` remove deprecated constants like `wait.INSTANCESTATUS_ACTIVE` when compared to `redis`

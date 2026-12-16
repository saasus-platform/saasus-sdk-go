# saasus-sdk-go

This is a SaaSus SDK for Go

## How to use

See the documentation [Implementation sample](https://github.com/saasus-platform/implementation-sample-api-go/)

## SDK version

The SDK sends `SaaSus-SDK-go/<version>` in the `User-Agent` header. The version
comes from `VERSION`, which `update-version.sh` keeps in sync with
`internal/sdkuseragent/version.go`.

The API release workflow runs `sh update-version.sh vX.Y.Z` before regenerating
the SDK. For a manual release, run the same command before creating the tag and
commit both files. CI runs `sh update-version.sh --check` on pull requests to
verify that the files agree.

`sdkuseragent.Set` runs in the client's request editor, before per-call
request editors. A per-call editor that sets `User-Agent` replaces the value,
including the SDK identifier.

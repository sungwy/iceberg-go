# Conformance fixtures (POC)

Pins [`sungwy/iceberg-testing`](https://github.com/sungwy/iceberg-testing) as a git
submodule at `iceberg-testing/`: language-neutral conformance fixtures for Apache
Iceberg, modeled on `apache/parquet-testing`. A `go test` suite walks the fixtures
and asserts each surface's contract. Each case is a subtest, so a divergence shows
up by id (`--- FAIL: TestTypeStrings/<case>`).

## Surfaces

- `type_strings_test.go` walks `table-spec/types/` (decimal, fixed, geometry): parse
  the schema-JSON type string, check the parsed fields, and re-serialize to the
  canonical form. Reject cases must be rejected.

Additive (fixtures present in the submodule, harness not yet wired):
`table-spec/transforms/bucket/` (Appendix B bucket-hash Known-Answer-Test) and
`table-spec/delete-formats/` (delete-file decode by field-id).

## Running

    git submodule update --init
    go test ./conformance/ -v

Without the submodule checked out, the test skips. The `Conformance` CI workflow
checks out the submodule and runs it.

## What it surfaces

Against the current iceberg-go, the type-string suite is green except one case:
`fixed-space-around`. iceberg-go accepts whitespace in `decimal( 9 , 2 )` (its decimal
parser allows `\s*` around the parameters) but rejects it in `fixed[ 8 ]` (its fixed
parser is `^\w+\[(\d+)\]$`, with no whitespace). The spec fixes one reading of
type-string whitespace; the fixture pins it, so the asymmetry shows up as a failing
subtest. That is the point of shared fixtures: this divergence is surfaced here, not
in production, and was not previously tracked in iceberg-go.

# demo-go-generated-good

A single Go module whose **generated code is already correctly excluded**:

- `internal/svc/` — real business code (~90% covered)
- `mocks/` — mockery output (excluded via `**/mocks/**`)
- `api/v1/` — protobuf + gRPC output (excluded via `**/*.pb.go`, `**/*_grpc.pb.go`)
- `gen/openapi/` — oapi-codegen output (excluded via `**/*.gen.go`)

`sonar-project.properties` already lists the generated-code globs in `sonar.exclusions`, so
the coverage Sonar reports (90%) matches the test-agent summary. No fix needed.

module grovehub/libs/platform

go 1.27.0

toolchain go1.27.3

require (
	google.golang.org/grpc v1.84.0
	grovehub/libs/core v0.0.0
)

require (
	github.com/google/uuid v1.6.0 // indirect
	golang.org/x/net v0.61.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.43.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261005182115-fad411399dd8 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace grovehub/libs/core => ../core

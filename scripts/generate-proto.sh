#!/bin/bash

set -e

echo "Generating Go code from proto files..."

mkdir -p pkg/pb/auth
mkdir -p pkg/pb/cinema
mkdir -p pkg/pb/rating
mkdir -p pkg/pb/user

echo "Generating auth.proto..."
protoc --go_out=pkg/pb/auth --go_opt=paths=source_relative \
    --go-grpc_out=pkg/pb/auth --go-grpc_opt=paths=source_relative \
    -I proto/auth -I . \
    auth.proto

echo "Generating cinema.proto..."
protoc --go_out=pkg/pb/cinema --go_opt=paths=source_relative \
    --go-grpc_out=pkg/pb/cinema --go-grpc_opt=paths=source_relative \
    -I proto/cinema -I . \
    cinema.proto

echo "Generating rating.proto..."
protoc --go_out=pkg/pb/rating --go_opt=paths=source_relative \
    --go-grpc_out=pkg/pb/rating --go-grpc_opt=paths=source_relative \
    -I proto/rating -I . \
    rating.proto

echo "Generating user.proto..."
protoc --go_out=pkg/pb/user --go_opt=paths=source_relative \
    --go-grpc_out=pkg/pb/user --go-grpc_opt=paths=source_relative \
    -I proto/user -I . \
    user.proto

echo "Proto generation completed successfully!"

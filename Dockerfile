FROM golang:1.23-bookworm AS build
RUN apt-get update && apt-get install -y --no-install-recommends protobuf-compiler && rm -rf /var/lib/apt/lists/*
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.5 && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
ENV PATH="/root/go/bin:${PATH}"
RUN mkdir -p gen/task/v1 && protoc --go_out=. --go_opt=module=github.com/safarov-nm/go-task-tracker \
    --go-grpc_out=. --go-grpc_opt=module=github.com/safarov-nm/go-task-tracker proto/task.proto
RUN go mod tidy && go test -v ./...
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server && \
    CGO_ENABLED=0 go build -o /out/client ./cmd/client

FROM alpine:3.21
RUN adduser -D app
USER app
COPY --from=build /out/server /server
COPY --from=build /out/client /client
EXPOSE 8080 9090
ENTRYPOINT ["/server"]

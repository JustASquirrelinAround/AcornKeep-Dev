FROM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=secret,id=ca,target=/etc/ssl/certs/ca-certificates.crt go mod download
RUN --mount=type=bind,target=/src CGO_ENABLED=0 go build -trimpath -o /acornkeep . && mkdir /data /backups
FROM scratch
COPY --from=build /acornkeep /acornkeep
COPY --from=build --chown=10001:10001 /data /data
COPY --from=build --chown=10001:10001 /backups /backups
USER 10001:10001
ENV ACORNKEEP_DATA=/data ACORNKEEP_LISTEN=0.0.0.0:8787
VOLUME ["/data","/backups"]
EXPOSE 8787
ENTRYPOINT ["/acornkeep"]

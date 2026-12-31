# Crash Tester

Crash Tester checks whether a command is safe to run again after it dies halfway.

It will run a command on a throwaway copy of the system, kill it before each change it makes, run it again, and compare the result with a clean run. The aim is to find installers, backups, migrations and scripts that leave a system damaged or stuck.

## Status

Early development. The command line exists, but testing a command is not implemented yet.

## Building

You need Linux and Go 1.27 or newer.

```bash
go build -o bin/crashtest ./cmd/crashtest
go test ./...
```

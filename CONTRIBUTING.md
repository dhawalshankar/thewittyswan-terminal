# Contributing

This is a personal portfolio project. Bug reports, accessibility feedback,
documentation improvements, and pull requests are welcome; open an issue
before starting substantial work.

## Development checks

Use the Go version in `go.mod` and run:

```powershell
gofmt -w .
go test -race ./...
go vet ./...
go build ./...
```

The repository's GitHub Actions workflow also runs `golangci-lint`; it is
currently advisory while existing findings are addressed (see
[issue #2](https://github.com/DhawalShankar/thewittyswan-terminal/issues/2)).
Do not include credentials, private infrastructure details, or personal
information in issues, test fixtures, or pull requests.

## Rights for contributions

The existing terminal and its code remain the property of Dhawal Shukla. A
pull request by itself does not transfer copyright. Before any third-party
code or content is merged, the contributor and maintainer must separately
agree in writing on an assignment of the necessary rights to the maintainer.
Contact the maintainer before submitting code if you are not willing to make
that agreement.

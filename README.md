# goffi

TrogonEngine’s fork of [go-webgpu/goffi](https://github.com/go-webgpu/goffi) calls native libraries from Go without a C compiler. It supports structs, variadic functions and [callbacks](docs/CALLBACK_ABI.md).

## Use in Go

With Go 1.25 or later, run these commands in your application module to match the [SDK pin](https://github.com/TrogonEngine/trogon/blob/main/go.mod).

```sh
go mod edit -replace=github.com/go-webgpu/goffi@v0.6.8=github.com/trogonengine/goffi@v0.6.9-0.20261213003626-41d17de267ef
go get github.com/go-webgpu/goffi/ffi@v0.6.8
```

Import `github.com/go-webgpu/goffi/ffi` and `github.com/go-webgpu/goffi/types`.
The [simple example](examples/simple/main.go) loads a library, resolves a symbol and calls it. Run `CGO_ENABLED=0 go -C examples/simple run .` from this checkout on Linux, macOS or Windows.

## Platform support

| Target | Coverage |
| --- | --- |
| Linux, macOS, Windows | Native tests on amd64 and arm64 |
| FreeBSD | VM tests on amd64, cross-builds on arm64 |
| [Android](docs/ANDROID.md) | arm64 API 29+ preview, callbacks disabled |

See [platform notes](docs/PLATFORMS.md) and [ABI tests](docs/ABI_CONFORMANCE.md).
On FreeBSD with cgo off, add `-gcflags=github.com/go-webgpu/goffi/internal/fakecgo=-std` to `go build`.

## Linking modes (Linux)

`CGO_ENABLED=0` still uses the system loader and libc. See the [musl guide](docs/MUSL.md) for Alpine.
For a fully static build, add `-tags goffi_static`. This disables library loading and errno capture.

With cgo on, Linux and FreeBSD amd64 builds load libraries through cgo, so goffi links next to other cgo code and with `-linkmode=external`, `c-shared` or `c-archive` ([#72](https://github.com/go-webgpu/goffi/issues/72) is fixed in this fork). `-tags goffi_dynimport` keeps the older dynamic-import stubs, which only link internally. On FreeBSD arm64 that loader is opt-in with `-tags goffi_cgo_dl`, because Go links cgo binaries there with GNU `ld.bfd` (`pkg install binutils`); elsewhere `goffi_cgo_dl` is accepted and changes nothing. With purego and cgo off, use `-tags nofakecgo` so only purego supplies the runtime shims.

[Architecture](docs/ARCHITECTURE.md) · [MIT license](LICENSE) · [Third-party notices](NOTICE)

The call interface follows [libffi](https://sourceware.org/libffi/). Runtime shims derive from [purego](https://github.com/ebitengine/purego) under Apache 2.0.

# goffi

TrogonEngine’s fork of [go-webgpu/goffi](https://github.com/go-webgpu/goffi) calls native libraries from Go without a C compiler. It supports structs, variadic functions and [callbacks](docs/CALLBACK_ABI.md).

## Use in Go

With Go 1.25 or later, run this in your application module:

```sh
go get github.com/trogonengine/goffi@main
```

Import `github.com/trogonengine/goffi/ffi` and `github.com/trogonengine/goffi/types`.
The [simple example](examples/simple/main.go) loads a library, resolves a symbol and calls it. Run `CGO_ENABLED=0 go -C examples/simple run .` from this checkout on Linux, macOS or Windows.

## Platform support

| Target | Coverage |
| --- | --- |
| Linux, macOS, Windows | Native tests on amd64 and arm64 |
| FreeBSD | VM tests on amd64, cross-builds on arm64 |
| [Android](docs/ANDROID.md) | arm64 API 29+ preview, callbacks disabled |

See [platform notes](docs/PLATFORMS.md) and [ABI tests](docs/ABI_CONFORMANCE.md).

## Linking modes (Linux)

`CGO_ENABLED=0` still uses the system loader and libc. See the [musl guide](docs/MUSL.md) for Alpine.
For a fully static build, add `-tags goffi_static`. This disables library loading and errno capture.

With cgo on, a Linux build that also links other cgo code, or uses `-linkmode=external`, `c-shared` or `c-archive`, needs `-tags goffi_cgo_dl`: goffi then loads libraries through cgo. It cannot be combined with `goffi_static`. FreeBSD can still [fail at link time](https://github.com/go-webgpu/goffi/issues/72). With purego and cgo off, use `-tags nofakecgo` so only purego supplies the runtime shims.

[Architecture](docs/ARCHITECTURE.md) · [MIT license](LICENSE) · [Third-party notices](NOTICE)

The call interface follows [libffi](https://sourceware.org/libffi/). Runtime shims derive from [purego](https://github.com/ebitengine/purego) under Apache 2.0.

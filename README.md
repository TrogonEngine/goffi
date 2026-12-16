# Trogon goffi

Call native libraries from Go without a C compiler: structs, variadic functions and [callbacks](docs/CALLBACK_ABI.md) included.

[Documentation](https://trogonengine.github.io/docs/goffi/) · [All modules](https://trogonengine.github.io/docs/#modules) · Fork of [go-webgpu/goffi](https://github.com/go-webgpu/goffi)

## Install

**Requirements:** Go 1.25 or newer

```sh
go get github.com/trogonengine/goffi@main
```

Import `github.com/trogonengine/goffi/ffi` and `github.com/trogonengine/goffi/types`. Use `@main`: the older tags come from upstream and carry its module path.

## Try it

```sh
CGO_ENABLED=0 go -C examples/simple run .
```

The [simple example](examples/simple/main.go) loads a library, finds a symbol and calls it, on Linux, macOS and Windows.

## Platform support

| Target | Coverage |
| --- | --- |
| Linux, macOS, Windows | Native tests on amd64 and arm64 |
| FreeBSD | VM tests on amd64, cross-builds on arm64 |
| [Android](docs/ANDROID.md) | arm64 API 29+ preview; tests run on an emulator (translated arm64) |

See [platform notes](docs/PLATFORMS.md) and [ABI tests](docs/ABI_CONFORMANCE.md).

## Linking modes (Linux)

`CGO_ENABLED=0` still uses the system loader and libc. musl systems such as Alpine are not supported.
For a fully static build, add `-tags goffi_static`. This disables library loading and errno capture.

With cgo on, Linux and FreeBSD amd64 builds load libraries through cgo, so goffi links next to other cgo code and with `-linkmode=external`, `c-shared` or `c-archive` ([#72](https://github.com/go-webgpu/goffi/issues/72) is fixed in this fork). `-tags goffi_dynimport` keeps the older dynamic-import stubs, which only link internally. On FreeBSD arm64 that loader is opt-in with `-tags goffi_cgo_dl`, because Go links cgo binaries there with GNU `ld.bfd` (`pkg install binutils`); elsewhere `goffi_cgo_dl` is accepted and changes nothing. With purego and cgo off, use `-tags nofakecgo` so only purego supplies the runtime shims.

## Documentation

- [Architecture](docs/ARCHITECTURE.md)
- [Platform notes](docs/PLATFORMS.md)
- [ABI tests](docs/ABI_CONFORMANCE.md)
- [Callbacks](docs/CALLBACK_ABI.md)
- [Android](docs/ANDROID.md)

## License

[MIT](LICENSE) · [Third-party notices](NOTICE). The call interface follows [libffi](https://sourceware.org/libffi/). Runtime shims derive from [purego](https://github.com/ebitengine/purego) under Apache 2.0.

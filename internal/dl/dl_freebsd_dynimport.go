//go:build freebsd && !(cgo && !goffi_dynimport && (amd64 || goffi_cgo_dl)) && !goffi_static

package dl

// Link to libc.so.7 functions using cgo_import_dynamic.
// Used with CGO_ENABLED=0 (where fakecgo provides the cgo runtime) and, under
// -tags goffi_dynimport, with CGO_ENABLED=1 (internal linking only, #72);
// other cgo builds load libraries through cgo (dl_cgo.go).
//
// On FreeBSD, dlopen/dlsym/dlclose are part of libc directly
// (unlike Linux where they're in a separate libdl.so.2).

//go:cgo_import_dynamic goffi_dlopen dlopen "libc.so.7"
//go:cgo_import_dynamic goffi_dlsym dlsym "libc.so.7"
//go:cgo_import_dynamic goffi_dlerror dlerror "libc.so.7"
//go:cgo_import_dynamic goffi_dlclose dlclose "libc.so.7"

// Force dependency on libc.so.7
//go:cgo_import_dynamic _ _ "libc.so.7"

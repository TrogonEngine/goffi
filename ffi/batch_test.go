package ffi

import (
	"bytes"
	"testing"
	"unsafe"
)

func batchSymbol(t testing.TB, name string) unsafe.Pointer {
	t.Helper()
	lib := systemLibC(t)
	h, err := LoadLibrary(lib)
	if err != nil {
		t.Skipf("LoadLibrary(%s): %v", lib, err)
	}
	sym, err := GetSymbol(h, name)
	if err != nil {
		t.Fatalf("GetSymbol(%s): %v", name, err)
	}
	return sym
}

// memcpyBatch builds a batch of memcpy calls that each copy one byte of src
// into dst in reverse, and returns the expected result. Later calls read
// what earlier ones wrote, so the order is checked too.
func memcpyBatch(memcpy unsafe.Pointer, dst, src []byte) ([]BatchCall, []byte) {
	n := len(src)
	calls := make([]BatchCall, 0, n+1)
	for i := 0; i < n; i++ {
		calls = append(calls, BatchCall{Fn: memcpy, Args: [8]uintptr{
			uintptr(unsafe.Pointer(&dst[n-1-i])), uintptr(unsafe.Pointer(&src[i])), 1,
		}})
	}
	// dst[0] = dst[n-1], after the copy above wrote it.
	calls = append(calls, BatchCall{Fn: memcpy, Args: [8]uintptr{
		uintptr(unsafe.Pointer(&dst[0])), uintptr(unsafe.Pointer(&dst[n-1])), 1,
	}})
	want := make([]byte, n)
	for i := range src {
		want[n-1-i] = src[i]
	}
	want[0] = want[n-1]
	return calls, want
}

var batchHeap [][]byte

func heapBytes(s string) []byte {
	b := append(make([]byte, 0, len(s)), s...)
	batchHeap = append(batchHeap, b)
	return b
}

func TestCallBatchMemcpy(t *testing.T) {
	memcpy := batchSymbol(t, "memcpy")
	for name, run := range map[string]func([]BatchCall) error{
		"CallBatch": CallBatch,
		"each":      callBatchEach,
	} {
		t.Run(name, func(t *testing.T) {
			src, dst := heapBytes("abcdefghijklmnop"), heapBytes("................")
			calls, want := memcpyBatch(memcpy, dst, src)
			if err := run(calls); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(dst, want) {
				t.Errorf("dst = %q, want %q", dst, want)
			}
		})
	}
}

func TestCallBatchEmpty(t *testing.T) {
	if err := CallBatch(nil); err != nil {
		t.Fatal(err)
	}
}

// BenchmarkCallBatch compares 256 calls to a small C function made one by
// one through CallFunction with the same calls made as one batch.
func BenchmarkCallBatch(b *testing.B) {
	memset := batchSymbol(b, "memset")
	buf := heapBytes("xxxxxxxxxxxxxxxx")
	p := uintptr(unsafe.Pointer(&buf[0]))
	const n = 256
	calls := make([]BatchCall, n)
	for i := range calls {
		calls[i] = BatchCall{Fn: memset, Args: [8]uintptr{p, uintptr(i), 16}}
	}
	b.Run("each", func(b *testing.B) {
		for range b.N {
			_ = callBatchEach(calls)
		}
		b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*n), "ns/call")
	})
	b.Run("batch", func(b *testing.B) {
		for range b.N {
			_ = CallBatch(calls)
		}
		b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*n), "ns/call")
	})
}

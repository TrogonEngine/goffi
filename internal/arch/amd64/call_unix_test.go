// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build amd64 && (linux || darwin || freebsd || netbsd)

package amd64

import (
	"testing"

	"github.com/trogonengine/goffi/types"
)

// scalarsOnly sends a call to executeScalars only when every argument is a
// scalar and the result does not come back through memory, and only as many
// arguments as its stack area holds.
func TestScalarsOnly(t *testing.T) {
	i64, f64 := types.SInt64TypeDescriptor, types.DoubleTypeDescriptor
	pair := &types.TypeDescriptor{Size: 16, Alignment: 8, Kind: types.StructType,
		Members: []*types.TypeDescriptor{i64, i64}}
	big := &types.TypeDescriptor{Size: 24, Alignment: 8, Kind: types.StructType,
		Members: []*types.TypeDescriptor{i64, i64, i64}}
	overAligned := &types.TypeDescriptor{Size: 8, Alignment: 16, Kind: types.SInt64Type}
	void := types.VoidTypeDescriptor
	n := func(t *types.TypeDescriptor, k int) []*types.TypeDescriptor {
		out := make([]*types.TypeDescriptor, k)
		for i := range out {
			out[i] = t
		}
		return out
	}
	for _, c := range []struct {
		name string
		ret  *types.TypeDescriptor
		args []*types.TypeDescriptor
		want bool
	}{
		{"none", void, nil, true},
		{"six mixed", f64, []*types.TypeDescriptor{i64, f64, i64, f64, i64, f64}, true},
		{"seven integers", void, n(i64, 7), true},
		{"fourteen doubles", f64, n(f64, 14), true},
		{"most integers the stack area holds", void, n(i64, sysvGPRs+smallStackWords), true},
		{"one integer more", void, n(i64, sysvGPRs+smallStackWords+1), false},
		{"struct argument", void, []*types.TypeDescriptor{i64, pair}, false},
		{"struct result in registers", pair, []*types.TypeDescriptor{i64}, true},
		{"struct result in memory", big, []*types.TypeDescriptor{i64}, false},
		{"argument aligned past its word", void, []*types.TypeDescriptor{overAligned}, false},
		{"void argument", void, []*types.TypeDescriptor{void}, false},
		{"negative kind", void, []*types.TypeDescriptor{{Kind: -1}}, false},
		{"unknown kind", void, []*types.TypeDescriptor{{Kind: types.PointerType + 1}}, false},
		{"wide stack argument", void, append(n(i64, sysvGPRs), &types.TypeDescriptor{Kind: types.SInt64Type, Size: 16, Alignment: 8}), false},
		{"argument without a type", void, []*types.TypeDescriptor{i64, nil}, false},
	} {
		cif := &types.CallInterface{ReturnType: c.ret, ArgTypes: c.args, ArgCount: len(c.args)}
		if got := scalarsOnly(cif); got != c.want {
			t.Errorf("%s: scalarsOnly = %v, want %v", c.name, got, c.want)
		}
	}
}

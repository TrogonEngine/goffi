// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build amd64 && (linux || darwin || freebsd || netbsd)

package amd64

import (
	"testing"

	"github.com/trogonengine/goffi/types"
)

// registersOnly sends a call to executeRegisters only when the general path
// would place every argument in a register too.
func TestRegistersOnly(t *testing.T) {
	i64, f64 := types.SInt64TypeDescriptor, types.DoubleTypeDescriptor
	pair := &types.TypeDescriptor{Size: 16, Alignment: 8, Kind: types.StructType,
		Members: []*types.TypeDescriptor{i64, i64}}
	big := &types.TypeDescriptor{Size: 24, Alignment: 8, Kind: types.StructType,
		Members: []*types.TypeDescriptor{i64, i64, i64}}
	void := types.VoidTypeDescriptor
	for _, c := range []struct {
		name string
		ret  *types.TypeDescriptor
		args []*types.TypeDescriptor
		want bool
	}{
		{"none", void, nil, true},
		{"six mixed", f64, []*types.TypeDescriptor{i64, f64, i64, f64, i64, f64}, true},
		{"six integers", void, []*types.TypeDescriptor{i64, i64, i64, i64, i64, i64}, true},
		{"seventh argument", void, []*types.TypeDescriptor{i64, i64, i64, i64, i64, i64, f64}, false},
		{"struct argument", void, []*types.TypeDescriptor{i64, pair}, false},
		{"struct result in registers", pair, []*types.TypeDescriptor{i64}, true},
		{"struct result in memory", big, []*types.TypeDescriptor{i64}, false},
	} {
		cif := &types.CallInterface{ReturnType: c.ret, ArgTypes: c.args, ArgCount: len(c.args)}
		if got := registersOnly(cif); got != c.want {
			t.Errorf("%s: registersOnly = %v, want %v", c.name, got, c.want)
		}
	}
}

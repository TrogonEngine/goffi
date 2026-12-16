// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Andrey Kolkov and GoGPU Contributors

//go:build arm64 && (linux || darwin || windows || freebsd || netbsd)

package arm64

import (
	"runtime"
	"testing"

	"github.com/trogonengine/goffi/types"
)

// scalarsOnly sends a call to executeScalars only when the general path would
// place every argument in the next register of its class or the next 8-byte
// stack slot.
func TestScalarsOnly(t *testing.T) {
	i32, i64, f32, f64 := types.SInt32TypeDescriptor, types.SInt64TypeDescriptor,
		types.FloatTypeDescriptor, types.DoubleTypeDescriptor
	pair := &types.TypeDescriptor{Size: 16, Alignment: 8, Kind: types.StructType,
		Members: []*types.TypeDescriptor{i64, i64}}
	void := types.VoidTypeDescriptor
	n := func(t *types.TypeDescriptor, k int) []*types.TypeDescriptor {
		out := make([]*types.TypeDescriptor, k)
		for i := range out {
			out[i] = t
		}
		return out
	}
	apple := isAppleOS(runtime.GOOS)
	windows := runtime.GOOS == "windows"
	for _, c := range []struct {
		name  string
		ret   *types.TypeDescriptor
		args  []*types.TypeDescriptor
		fixed int
		want  bool
	}{
		{"none", void, nil, 0, true},
		{"eight mixed", f64, []*types.TypeDescriptor{i64, f64, i32, f32, i64, f64, i32, f32}, 0, true},
		{"eight integers", i64, n(i64, 8), 0, true},
		{"nine integers", i64, n(i32, 9), 0, !apple},
		{"most the stack area holds", void, n(i64, nRegs+smallStackWords), 0, !apple},
		{"one more", void, n(i64, nRegs+smallStackWords+1), 0, false},
		{"struct argument", void, []*types.TypeDescriptor{i64, pair}, 0, false},
		{"struct result", pair, []*types.TypeDescriptor{i64}, 0, true},
		{"variadic", i32, []*types.TypeDescriptor{i64, i64, f64}, 2, !apple && !windows},
		{"void argument", void, []*types.TypeDescriptor{void}, 0, false},
		{"negative kind", void, []*types.TypeDescriptor{{Kind: -1}}, 0, false},
		{"unknown kind", void, []*types.TypeDescriptor{{Kind: types.PointerType + 1}}, 0, false},
		{"wide stack argument", void, append(n(i64, nRegs), &types.TypeDescriptor{Kind: types.SInt64Type, Size: 16, Alignment: 8}), 0, false},
		{"aligned second stack argument", void, append(n(i64, nRegs+1), &types.TypeDescriptor{Kind: types.SInt64Type, Size: 8, Alignment: 16}), 0, false},
		{"argument without a type", void, []*types.TypeDescriptor{i64, nil}, 0, false},
	} {
		cif := &types.CallInterface{ReturnType: c.ret, ArgTypes: c.args, ArgCount: len(c.args),
			FixedArgCount: c.fixed}
		if got := scalarsOnly(cif); got != c.want {
			t.Errorf("%s: scalarsOnly = %v, want %v", c.name, got, c.want)
		}
	}
}

// For every signature scalarsOnly accepts, executeScalars must put each
// argument where the general path does: the same register of the same class
// or the same stack offset. argPlacer is the general path's layout.
func TestScalarsOnlyMatchesLayout(t *testing.T) {
	kinds := []*types.TypeDescriptor{
		types.SInt8TypeDescriptor, types.UInt16TypeDescriptor, types.SInt32TypeDescriptor,
		types.UInt64TypeDescriptor, types.PointerTypeDescriptor, types.FloatTypeDescriptor,
		types.DoubleTypeDescriptor,
	}
	for _, goos := range []string{"linux", "windows", "darwin"} {
		for seed := 0; seed < 400; seed++ {
			nargs := seed % (nRegs + smallStackWords + 1)
			args := make([]*types.TypeDescriptor, nargs)
			for i := range args {
				args[i] = kinds[(seed*7+i*i+3*i)%len(kinds)]
			}
			cif := &types.CallInterface{ReturnType: types.VoidTypeDescriptor, ArgTypes: args, ArgCount: nargs}
			if isAppleOS(goos) && nargs > nRegs {
				continue // the general path packs Apple stack arguments
			}
			p := newArgPlacer(cif, goos)
			ng, nf := 0, 0
			var off uintptr
			for i, a := range args {
				loc, err := p.next(i)
				if err != nil {
					t.Fatal(err)
				}
				isFloat := a.Kind == types.FloatType || a.Kind == types.DoubleType
				switch {
				case isFloat && nf < nRegs:
					if loc.kind != locFPR || loc.reg != nf {
						t.Fatalf("%s %v: argument %d: general path %+v, scalar path V%d", goos, args, i, loc, nf)
					}
					nf++
				case !isFloat && ng < nRegs:
					if loc.kind != locGPR || loc.reg != ng {
						t.Fatalf("%s %v: argument %d: general path %+v, scalar path X%d", goos, args, i, loc, ng)
					}
					ng++
				default:
					if loc.kind != locStack || loc.offset != off {
						t.Fatalf("%s %v: argument %d: general path %+v, scalar path [sp+%d]", goos, args, i, loc, off)
					}
					off += 8
				}
			}
		}
	}
}

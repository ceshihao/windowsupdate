/*
Copyright 2026 Zheng Dayu
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package windowsupdate

import (
	"math"
	"testing"

	"github.com/go-ole/go-ole"
)

// The numeric converters switch on every Go type that go-ole's VARIANT.Value
// can produce (VT_I1 through VT_UINT_PTR). These tests are platform
// independent because the switch only inspects VARIANT.VT and VARIANT.Val.
func TestVariantNumericConverters_AllVariantTypes(t *testing.T) {
	tests := []struct {
		name    string
		variant *ole.VARIANT
		int32   int32
		int64   int64
		float64 float64
		float32 float32
	}{
		{"VT_EMPTY", &ole.VARIANT{VT: ole.VT_EMPTY, Val: 0}, 0, 0, 0, 0},
		{"VT_I1", &ole.VARIANT{VT: ole.VT_I1, Val: -3}, -3, -3, -3, -3},
		{"VT_UI1", &ole.VARIANT{VT: ole.VT_UI1, Val: 200}, 200, 200, 200, 200},
		{"VT_I2", &ole.VARIANT{VT: ole.VT_I2, Val: -258}, -258, -258, -258, -258},
		{"VT_UI2", &ole.VARIANT{VT: ole.VT_UI2, Val: 65530}, 65530, 65530, 65530, 65530},
		{"VT_I4", &ole.VARIANT{VT: ole.VT_I4, Val: -1}, -1, -1, -1, -1},
		{"VT_UI4", &ole.VARIANT{VT: ole.VT_UI4, Val: 1033}, 1033, 1033, 1033, 1033},
		{"VT_I8", &ole.VARIANT{VT: ole.VT_I8, Val: 7}, 7, 7, 7, 7},
		{"VT_UI8", &ole.VARIANT{VT: ole.VT_UI8, Val: 5}, 5, 5, 5, 5},
		{"VT_INT", &ole.VARIANT{VT: ole.VT_INT, Val: -9}, -9, -9, -9, -9},
		{"VT_UINT", &ole.VARIANT{VT: ole.VT_UINT, Val: 11}, 11, 11, 11, 11},
		// VARIANT.Value maps VT_INT_PTR/VT_UINT_PTR to uintptr, which the
		// numeric converters deliberately treat as an unsupported type.
		{"VT_INT_PTR", &ole.VARIANT{VT: ole.VT_INT_PTR, Val: 4}, 0, 0, 0, 0},
		{"VT_R4", &ole.VARIANT{VT: ole.VT_R4, Val: int64(math.Float32bits(1.5))}, 0, 0, 1.5, 1.5},
		{"VT_R8", &ole.VARIANT{VT: ole.VT_R8, Val: int64(math.Float64bits(2.5))}, 0, 0, 2.5, 2.5},
		{"VT_BOOL", &ole.VARIANT{VT: ole.VT_BOOL, Val: 0xffff}, 0, 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := variantToInt32(tt.variant); got != tt.int32 {
				t.Errorf("variantToInt32() = %d, want %d", got, tt.int32)
			}
			if got := variantToInt64(tt.variant); got != tt.int64 {
				t.Errorf("variantToInt64() = %d, want %d", got, tt.int64)
			}
			if got := variantToFloat64(tt.variant); got != tt.float64 {
				t.Errorf("variantToFloat64() = %v, want %v", got, tt.float64)
			}
			if got := variantToFloat32(tt.variant); got != tt.float32 {
				t.Errorf("variantToFloat32() = %v, want %v", got, tt.float32)
			}
		})
	}
}

func TestVariantConverters_NonNumericAndEmpty(t *testing.T) {
	if got := variantToIDispatch(&ole.VARIANT{VT: ole.VT_EMPTY}); got != nil {
		t.Errorf("variantToIDispatch(VT_EMPTY) = %v, want nil", got)
	}
	if got := variantToString(&ole.VARIANT{VT: ole.VT_BOOL, Val: 0xffff}); got != "" {
		t.Errorf("variantToString(VT_BOOL) = %q, want empty string", got)
	}
	if got := variantToBool(&ole.VARIANT{VT: ole.VT_I4, Val: 1}); got {
		t.Error("variantToBool(VT_I4) = true, want false")
	}
	if got := variantToTime(&ole.VARIANT{VT: ole.VT_I4, Val: 1}); got != nil {
		t.Errorf("variantToTime(VT_I4) = %v, want nil", got)
	}
	if got := variantToByteSlice(nil); got != nil {
		t.Errorf("variantToByteSlice(nil) = %v, want nil", got)
	}
	if got := variantToByteSlice(&ole.VARIANT{VT: ole.VT_I4, Val: 1}); got != nil {
		t.Errorf("variantToByteSlice(VT_I4) = %v, want nil", got)
	}
}

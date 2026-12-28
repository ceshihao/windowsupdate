/*
Copyright 2022 Zheng Dayu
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
	"time"

	"github.com/go-ole/go-ole"
)

func toIDispatchErr(result *ole.VARIANT, err error) (*ole.IDispatch, error) {
	if err != nil {
		return nil, err
	}
	return variantToIDispatch(result), nil
}

// toByteSliceErr converts a VARIANT holding a SAFEARRAY of bytes (VT_ARRAY|VT_UI1)
// into a []byte. Empty/null/non-array variants convert to nil.
func toByteSliceErr(result *ole.VARIANT, err error) ([]byte, error) {
	if err != nil {
		return nil, err
	}
	return variantToByteSlice(result), nil
}

func variantToByteSlice(result *ole.VARIANT) []byte {
	if result == nil || result.VT&ole.VT_ARRAY == 0 {
		return nil
	}
	arr := result.ToArray()
	if arr == nil {
		return nil
	}
	return arr.ToByteArray()
}

func toInt64Err(result *ole.VARIANT, err error) (int64, error) {
	if err != nil {
		return 0, err
	}
	return variantToInt64(result), nil
}

func toInt32Err(result *ole.VARIANT, err error) (int32, error) {
	if err != nil {
		return 0, err
	}
	return variantToInt32(result), nil
}

func toFloat64Err(result *ole.VARIANT, err error) (float64, error) {
	if err != nil {
		return 0, err
	}
	return variantToFloat64(result), nil
}

func toFloat32Err(result *ole.VARIANT, err error) (float32, error) {
	if err != nil {
		return 0, err
	}
	return variantToFloat32(result), nil
}

func toStringErr(result *ole.VARIANT, err error) (string, error) {
	if err != nil {
		return "", err
	}
	return variantToString(result), nil
}

func toBoolErr(result *ole.VARIANT, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	return variantToBool(result), nil
}

func toTimeErr(result *ole.VARIANT, err error) (*time.Time, error) {
	if err != nil {
		return nil, err
	}
	return variantToTime(result), nil
}

func variantToIDispatch(v *ole.VARIANT) *ole.IDispatch {
	value := v.Value()
	if value == nil {
		return nil
	}
	return v.ToIDispatch()
}

// The numeric converters below accept every integer/floating VARIANT type
// returned by go-ole's VARIANT.Value: WUA exposes some members as unsigned
// or differently-sized types (for example LCID/VT_UI4, ULONG_PTR/VT_UI8).
// They never panic on an unexpected variant type; unsupported types convert
// to the zero value.

func variantToInt32(v *ole.VARIANT) int32 {
	switch value := v.Value().(type) {
	case nil:
		return 0
	case int:
		return int32(value)
	case int8:
		return int32(value)
	case int16:
		return int32(value)
	case int32:
		return int32(value)
	case int64:
		return int32(value)
	case uint:
		return int32(value)
	case uint8:
		return int32(value)
	case uint16:
		return int32(value)
	case uint32:
		return int32(value)
	case uint64:
		return int32(value)
	default:
		return 0
	}
}

func variantToInt64(v *ole.VARIANT) int64 {
	switch value := v.Value().(type) {
	case nil:
		return 0
	case int:
		return int64(value)
	case int8:
		return int64(value)
	case int16:
		return int64(value)
	case int32:
		return int64(value)
	case int64:
		return value
	case uint:
		return int64(value)
	case uint8:
		return int64(value)
	case uint16:
		return int64(value)
	case uint32:
		return int64(value)
	case uint64:
		return int64(value)
	default:
		return 0
	}
}

func variantToFloat64(v *ole.VARIANT) float64 {
	switch value := v.Value().(type) {
	case nil:
		return 0
	case float64:
		return value
	case float32:
		return float64(value)
	case int:
		return float64(value)
	case int8:
		return float64(value)
	case int16:
		return float64(value)
	case int32:
		return float64(value)
	case int64:
		return float64(value)
	case uint:
		return float64(value)
	case uint8:
		return float64(value)
	case uint16:
		return float64(value)
	case uint32:
		return float64(value)
	case uint64:
		return float64(value)
	default:
		return 0
	}
}

func variantToFloat32(v *ole.VARIANT) float32 {
	switch value := v.Value().(type) {
	case nil:
		return 0
	case float32:
		return value
	case float64:
		return float32(value)
	case int:
		return float32(value)
	case int8:
		return float32(value)
	case int16:
		return float32(value)
	case int32:
		return float32(value)
	case int64:
		return float32(value)
	case uint:
		return float32(value)
	case uint8:
		return float32(value)
	case uint16:
		return float32(value)
	case uint32:
		return float32(value)
	case uint64:
		return float32(value)
	default:
		return 0
	}
}

func variantToString(v *ole.VARIANT) string {
	value, ok := v.Value().(string)
	if !ok {
		return ""
	}
	return value
}

func variantToBool(v *ole.VARIANT) bool {
	value, ok := v.Value().(bool)
	if !ok {
		return false
	}
	return value
}

func variantToTime(v *ole.VARIANT) *time.Time {
	value, ok := v.Value().(time.Time)
	if !ok {
		return nil
	}
	return &value
}

//go:build windows
// +build windows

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
	"testing"
	"time"

	"github.com/go-ole/go-ole/oleutil"
)

// TestMockDispatch_ScalarProperties validates the mock itself before other
// tests rely on it: every scalar VARIANT type must round-trip through
// go-ole's real GetIDsOfNames/Invoke syscall path.
func TestMockDispatch_ScalarProperties(t *testing.T) {
	m := newMockDispatch(map[string]interface{}{
		"Int32":   int32(-42),
		"Int64":   int64(1 << 40),
		"Bool":    true,
		"String":  "hello",
		"Float64": float64(2.5),
		"Float32": float32(1.25),
		"Empty":   nil,
	})
	defer m.cleanup()
	disp := m.dispatch()

	if v, err := toInt32Err(oleutil.GetProperty(disp, "Int32")); err != nil || v != -42 {
		t.Fatalf("Int32 = %d, err = %v; want -42, nil", v, err)
	}
	if v, err := toInt64Err(oleutil.GetProperty(disp, "Int64")); err != nil || v != 1<<40 {
		t.Fatalf("Int64 = %d, err = %v; want 1<<40, nil", v, err)
	}
	if v, err := toBoolErr(oleutil.GetProperty(disp, "Bool")); err != nil || !v {
		t.Fatalf("Bool = %v, err = %v; want true, nil", v, err)
	}
	if v, err := toStringErr(oleutil.GetProperty(disp, "String")); err != nil || v != "hello" {
		t.Fatalf("String = %q, err = %v; want hello, nil", v, err)
	}
	if v, err := toFloat64Err(oleutil.GetProperty(disp, "Float64")); err != nil || v != 2.5 {
		t.Fatalf("Float64 = %v, err = %v; want 2.5, nil", v, err)
	}
	if v, err := toFloat32Err(oleutil.GetProperty(disp, "Float32")); err != nil || v != 1.25 {
		t.Fatalf("Float32 = %v, err = %v; want 1.25, nil", v, err)
	}
	if v, err := toInt32Err(oleutil.GetProperty(disp, "Empty")); err != nil || v != 0 {
		t.Fatalf("Empty = %d, err = %v; want 0, nil", v, err)
	}
}

func TestMockDispatch_DateProperty(t *testing.T) {
	want := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	m := newMockDispatch(map[string]interface{}{"Date": want})
	defer m.cleanup()

	got, err := toTimeErr(oleutil.GetProperty(m.dispatch(), "Date"))
	if err != nil {
		t.Fatalf("Date error: %v", err)
	}
	if got == nil || !got.Equal(want) {
		t.Fatalf("Date = %v; want %v", got, want)
	}
}

func TestMockDispatch_UnknownNameFails(t *testing.T) {
	m := newMockDispatch(map[string]interface{}{"Known": int32(1)})
	defer m.cleanup()

	if _, err := oleutil.GetProperty(m.dispatch(), "Missing"); err == nil {
		t.Fatal("expected DISP_E_UNKNOWNNAME for unregistered property")
	}
}

func TestMockDispatch_ErrorProperty(t *testing.T) {
	m := newMockDispatch(map[string]interface{}{
		"Broken": &mockError{Code: uintptr(0x80070005)},
	})
	defer m.cleanup()

	if _, err := oleutil.GetProperty(m.dispatch(), "Broken"); err == nil {
		t.Fatal("expected error HRESULT from mock property")
	}
}

func TestMockDispatch_DispatchAndUnknownProperties(t *testing.T) {
	child := newMockDispatch(map[string]interface{}{"Title": "child"})
	defer child.cleanup()
	parent := newMockDispatch(map[string]interface{}{
		"Child":   child,
		"NewEnum": child.unknown(),
	})
	defer parent.cleanup()

	got, err := toIDispatchErr(oleutil.GetProperty(parent.dispatch(), "Child"))
	if err != nil || got == nil {
		t.Fatalf("Child dispatch = %v, err = %v", got, err)
	}
	if v, err := toStringErr(oleutil.GetProperty(got, "Title")); err != nil || v != "child" {
		t.Fatalf("child Title = %q, err = %v", v, err)
	}

	enum, err := oleutil.GetProperty(parent.dispatch(), "NewEnum")
	if err != nil {
		t.Fatalf("NewEnum error: %v", err)
	}
	if enum.ToIUnknown() == nil {
		t.Fatal("NewEnum should convert to IUnknown")
	}
}

func TestMockDispatch_ItemsAndCount(t *testing.T) {
	first := newMockDispatch(map[string]interface{}{"Name": "first"})
	defer first.cleanup()
	second := newMockDispatch(map[string]interface{}{"Name": "second"})
	defer second.cleanup()
	coll := newMockDispatchItems([]interface{}{first, second})
	defer coll.cleanup()

	count, err := toInt32Err(oleutil.GetProperty(coll.dispatch(), "Count"))
	if err != nil || count != 2 {
		t.Fatalf("Count = %d, err = %v; want 2, nil", count, err)
	}
	for i, want := range []string{"first", "second"} {
		item, err := toIDispatchErr(oleutil.GetProperty(coll.dispatch(), "Item", i))
		if err != nil || item == nil {
			t.Fatalf("Item(%d) = %v, err = %v", i, item, err)
		}
		if name, err := toStringErr(oleutil.GetProperty(item, "Name")); err != nil || name != want {
			t.Fatalf("Item(%d).Name = %q, err = %v; want %q", i, name, err, want)
		}
	}
}

func TestMockDispatch_PutPropertyRecords(t *testing.T) {
	m := newMockDispatch(map[string]interface{}{
		"Flag": false,
		"Text": "",
	})
	defer m.cleanup()

	if _, err := oleutil.PutProperty(m.dispatch(), "Flag", true); err != nil {
		t.Fatalf("PutProperty Flag error: %v", err)
	}
	if got := m.put("Flag"); got != true {
		t.Fatalf("recorded Flag put = %v; want true", got)
	}
	if _, err := oleutil.PutProperty(m.dispatch(), "Text", "value"); err != nil {
		t.Fatalf("PutProperty Text error: %v", err)
	}
	if got := m.put("Text"); got != "value" {
		t.Fatalf("recorded Text put = %v; want value", got)
	}
}

func TestMockDispatch_CallMethodRecords(t *testing.T) {
	m := newMockDispatch(map[string]interface{}{
		"DoWork": nil,
	})
	defer m.cleanup()

	if _, err := oleutil.CallMethod(m.dispatch(), "DoWork", "path", true, int32(7)); err != nil {
		t.Fatalf("CallMethod error: %v", err)
	}
	calls := m.methodCalls("DoWork")
	if len(calls) != 1 {
		t.Fatalf("recorded %d calls; want 1", len(calls))
	}
	args := calls[0].Args
	if len(args) != 3 || args[0] != "path" || args[1] != true || args[2] != int32(7) {
		t.Fatalf("recorded args = %v; want [path true 7]", args)
	}
}

func TestMockDispatch_ByteArrayProperty(t *testing.T) {
	want := []byte{1, 2, 3, 255}
	m := newMockDispatch(map[string]interface{}{"Cert": want})
	defer m.cleanup()

	result, err := oleutil.GetProperty(m.dispatch(), "Cert")
	if err != nil {
		t.Fatalf("Cert error: %v", err)
	}
	array := result.ToArray()
	if array == nil {
		t.Fatal("Cert should be a safearray variant")
	}
	got := array.ToByteArray()
	if len(got) != len(want) {
		t.Fatalf("Cert bytes = %v; want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Cert bytes = %v; want %v", got, want)
		}
	}
}

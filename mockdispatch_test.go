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
	"math"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/go-ole/go-ole"
)

// This file provides a test-only in-process IDispatch implementation so the
// converters, getters and setters can be exercised against realistic COM
// semantics in Windows CI without a live Windows Update Agent. It uses the
// same syscall.NewCallback vtable technique as olecallback.go: every handler
// signature is 100% uintptr as required by syscall.NewCallback.
//
// The mock answers GetIDsOfNames/Invoke from a per-object property table.
// Unknown names fail with DISP_E_UNKNOWNNAME, which also exercises the
// error-swallowing branches used for newer-interface properties. PROPERTYPUT
// values and METHOD invocations are recorded so tests can assert on them.

type mockDispatchVtbl struct {
	pQueryInterface   uintptr
	pAddRef           uintptr
	pRelease          uintptr
	pGetTypeInfoCount uintptr
	pGetTypeInfo      uintptr
	pGetIDsOfNames    uintptr
	pInvoke           uintptr
}

// mockDispatch: lpVtbl MUST be the first field (the COM interface pointer
// points to it). Instances are kept alive for the whole test binary through
// mockKeepAlive so the GC never collects memory referenced only by uintptr.
type mockDispatch struct {
	lpVtbl *mockDispatchVtbl
	ref    int32
	state  *mockState
}

// mockError makes the mock return a failing HRESULT for one property/method.
type mockError struct {
	Code uintptr
}

type mockCall struct {
	Name string
	Args []interface{}
}

type mockState struct {
	mu      sync.Mutex
	props   map[string]interface{}
	puts    map[string]interface{}
	putArgs map[string][]interface{}
	calls   []mockCall
	items   []interface{}
	dispids map[string]int32
	names   map[int32]string
	nextID  int32
	bstrs   []*int16
	arrays  []uintptr
	// retained holds interface pointers the mock AddRef'd when recording them,
	// released again by cleanup.
	retained []uintptr
}

var (
	mockVtblOnce sync.Once
	mockVtbl     *mockDispatchVtbl
	mockKeepMu   sync.Mutex
	mockKeep     []*mockDispatch

	hrMockUnknownName = uintptr(0x80020006) // DISP_E_UNKNOWNNAME
	hrMockNotImpl     = uintptr(0x80004001) // E_NOTIMPL

	modoleaut32               = syscall.NewLazyDLL("oleaut32.dll")
	procSafeArrayCreateVector = modoleaut32.NewProc("SafeArrayCreateVector")
	procSafeArrayAccessData   = modoleaut32.NewProc("SafeArrayAccessData")
	procSafeArrayUnaccessData = modoleaut32.NewProc("SafeArrayUnaccessData")
	procSafeArrayDestroy      = modoleaut32.NewProc("SafeArrayDestroy")
	mockIIDIDispatch          = ole.NewGUID("{00020400-0000-0000-C000-000000000046}")
)

func getMockVtbl() *mockDispatchVtbl {
	mockVtblOnce.Do(func() {
		mockVtbl = &mockDispatchVtbl{
			pQueryInterface:   syscall.NewCallback(mockQueryInterface),
			pAddRef:           syscall.NewCallback(mockAddRef),
			pRelease:          syscall.NewCallback(mockRelease),
			pGetTypeInfoCount: syscall.NewCallback(mockGetTypeInfoCount),
			pGetTypeInfo:      syscall.NewCallback(mockGetTypeInfo),
			pGetIDsOfNames:    syscall.NewCallback(mockGetIDsOfNames),
			pInvoke:           syscall.NewCallback(mockInvoke),
		}
	})
	return mockVtbl
}

// newMockDispatch builds a mock IDispatch answering the given property table.
// Values may be nil (VT_EMPTY), any Go integer type (VT_I1..VT_UINT_PTR), bool,
// string, float64, float32, time.Time, []byte (VT_ARRAY|VT_UI1), *mockDispatch /
// *ole.IDispatch / *ole.IUnknown (VT_DISPATCH / VT_UNKNOWN) or *mockError
// (failing HRESULT for both reads and writes of that name).
func newMockDispatch(props map[string]interface{}) *mockDispatch {
	state := &mockState{
		props:   props,
		puts:    map[string]interface{}{},
		putArgs: map[string][]interface{}{},
		dispids: map[string]int32{},
		names:   map[int32]string{},
		nextID:  1,
	}
	for name := range props {
		state.dispids[name] = state.nextID
		state.names[state.nextID] = name
		state.nextID++
	}
	m := &mockDispatch{lpVtbl: getMockVtbl(), ref: 1, state: state}
	mockKeepMu.Lock()
	mockKeep = append(mockKeep, m)
	mockKeepMu.Unlock()
	return m
}

// newMockDispatchItems builds a collection-like mock: Count plus Item(index)
// returning items[index].
func newMockDispatchItems(items []interface{}) *mockDispatch {
	m := newMockDispatch(map[string]interface{}{
		"Count": int32(len(items)),
		"Item":  nil,
	})
	m.state.items = items
	return m
}

func (m *mockDispatch) dispatch() *ole.IDispatch {
	return (*ole.IDispatch)(unsafe.Pointer(m))
}

func (m *mockDispatch) unknown() *ole.IUnknown {
	return (*ole.IUnknown)(unsafe.Pointer(m))
}

// put returns the last value written through PROPERTYPUT for name.
func (m *mockDispatch) put(name string) interface{} {
	m.state.mu.Lock()
	defer m.state.mu.Unlock()
	return m.state.puts[name]
}

// putArgs returns all natural-order arguments of the last PROPERTYPUT for
// name (indexes first, assigned value last).
func (m *mockDispatch) putArgs(name string) []interface{} {
	m.state.mu.Lock()
	defer m.state.mu.Unlock()
	return m.state.putArgs[name]
}

// methodCalls returns the recorded METHOD invocations for name.
func (m *mockDispatch) methodCalls(name string) []mockCall {
	m.state.mu.Lock()
	defer m.state.mu.Unlock()
	var result []mockCall
	for _, call := range m.state.calls {
		if call.Name == name {
			result = append(result, call)
		}
	}
	return result
}

// cleanup releases BSTRs and safearrays allocated by the mock, plus the
// interface pointers it retained while recording arguments.
func (m *mockDispatch) cleanup() {
	m.state.mu.Lock()
	defer m.state.mu.Unlock()
	for _, bstr := range m.state.bstrs {
		ole.SysFreeString(bstr)
	}
	m.state.bstrs = nil
	for _, array := range m.state.arrays {
		_, _, _ = procSafeArrayDestroy.Call(array)
	}
	m.state.arrays = nil
	for _, ptr := range m.state.retained {
		mockCallVtableSlot(ptr, 2) // IUnknown::Release
	}
	m.state.retained = nil
}

// mockRetainPointer records an interface pointer and AddRef's it, mirroring a
// COM server that keeps an argument it was handed.
func mockRetainPointer(state *mockState, ptr uintptr) {
	state.retained = append(state.retained, ptr)
	mockCallVtableSlot(ptr, 1) // IUnknown::AddRef
}

// mockCallVtableSlot calls an IUnknown slot (0 QueryInterface, 1 AddRef,
// 2 Release) on an interface pointer. The pointer may belong to a real WUA
// object or to another mock, so the call goes through the object's vtable.
func mockCallVtableSlot(ptr uintptr, slot int) {
	vtbl := *(*uintptr)(unsafe.Pointer(ptr))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(slot)*unsafe.Sizeof(uintptr(0))))
	_, _, _ = syscall.SyscallN(fn, ptr)
}

func mockQueryInterface(this, iid, ppvObject uintptr) uintptr {
	if ppvObject == 0 {
		return hrEPointer
	}
	out := (*uintptr)(unsafe.Pointer(ppvObject))
	if iid == 0 {
		*out = 0
		return hrENoInterface
	}
	guid := (*ole.GUID)(unsafe.Pointer(iid))
	if ole.IsEqualGUID(guid, ole.IID_IUnknown) || ole.IsEqualGUID(guid, mockIIDIDispatch) {
		p := (*mockDispatch)(unsafe.Pointer(this))
		atomic.AddInt32(&p.ref, 1)
		*out = this
		return hrSOK
	}
	*out = 0
	return hrENoInterface
}

func mockAddRef(this uintptr) uintptr {
	p := (*mockDispatch)(unsafe.Pointer(this))
	return uintptr(uint32(atomic.AddInt32(&p.ref, 1)))
}

func mockRelease(this uintptr) uintptr {
	p := (*mockDispatch)(unsafe.Pointer(this))
	return uintptr(uint32(atomic.AddInt32(&p.ref, -1)))
}

func mockGetTypeInfoCount(this, pctinfo uintptr) uintptr {
	if pctinfo != 0 {
		*(*uint32)(unsafe.Pointer(pctinfo)) = 0
	}
	return hrSOK
}

func mockGetTypeInfo(this, itinfo, lcid, pptinfo uintptr) uintptr {
	return hrMockNotImpl
}

func mockUTF16PtrToString(p *uint16) string {
	if p == nil {
		return ""
	}
	length := 0
	for cursor := p; *cursor != 0; cursor = (*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(cursor)) + 2)) {
		length++
	}
	return syscall.UTF16ToString(unsafe.Slice(p, length))
}

func mockGetIDsOfNames(this, riid, rgszNames, cNames, lcid, rgDispId uintptr) uintptr {
	p := (*mockDispatch)(unsafe.Pointer(this))
	p.state.mu.Lock()
	defer p.state.mu.Unlock()
	names := unsafe.Slice((**uint16)(unsafe.Pointer(rgszNames)), int(cNames))
	ids := unsafe.Slice((*int32)(unsafe.Pointer(rgDispId)), int(cNames))
	for i := 0; i < int(cNames); i++ {
		name := mockUTF16PtrToString(names[i])
		id, ok := p.state.dispids[name]
		if !ok {
			ids[i] = -1
			return hrMockUnknownName
		}
		ids[i] = id
	}
	return hrSOK
}

// mockDecodeArgs reads DISPPARAMS arguments back into natural order. Values
// are copied (Value() copies scalars and strings) because go-ole frees BSTR
// arguments right after Invoke returns. Interface pointers are kept as raw
// uintptr and AddRef'd, like a real COM server retaining an argument, so tests
// can still inspect them after the caller released its own reference.
func mockDecodeArgs(state *mockState, dispParams uintptr) []interface{} {
	if dispParams == 0 {
		return nil
	}
	type dispParamsLayout struct {
		rgvarg            uintptr
		rgdispidNamedArgs uintptr
		cArgs             uint32
		cNamedArgs        uint32
	}
	params := (*dispParamsLayout)(unsafe.Pointer(dispParams))
	if params.cArgs == 0 || params.rgvarg == 0 {
		return nil
	}
	variants := unsafe.Slice((*ole.VARIANT)(unsafe.Pointer(params.rgvarg)), int(params.cArgs))
	args := make([]interface{}, 0, len(variants))
	for i := len(variants) - 1; i >= 0; i-- {
		v := &variants[i]
		if v.VT == ole.VT_DISPATCH || v.VT == ole.VT_UNKNOWN {
			if v.Val != 0 {
				mockRetainPointer(state, uintptr(v.Val))
			}
			args = append(args, uintptr(v.Val))
			continue
		}
		args = append(args, v.Value())
	}
	return args
}

func mockInvoke(this, dispid, riid, lcid, flags, dispParams, varResult, excepInfo, argErr uintptr) uintptr {
	p := (*mockDispatch)(unsafe.Pointer(this))
	p.state.mu.Lock()
	defer p.state.mu.Unlock()

	name, ok := p.state.names[int32(dispid)]
	if !ok {
		return hrMockUnknownName
	}
	args := mockDecodeArgs(p.state, dispParams)

	if flags&(ole.DISPATCH_PROPERTYPUT|ole.DISPATCH_PROPERTYPUTREF) != 0 {
		// A property table entry may also describe a write failure, mirroring
		// a real object that rejects the assignment (read-only property,
		// invalid argument, ...).
		if mockErr, ok := p.state.props[name].(*mockError); ok {
			return mockErr.Code
		}
		var value interface{}
		if len(args) > 0 {
			// For indexed property puts the assigned value is the last
			// natural-order argument; preceding arguments are indexes.
			value = args[len(args)-1]
		}
		p.state.puts[name] = value
		p.state.putArgs[name] = args
		return hrSOK
	}
	if flags&ole.DISPATCH_METHOD != 0 {
		p.state.calls = append(p.state.calls, mockCall{Name: name, Args: args})
	}

	value, ok := p.state.props[name]
	if !ok {
		return hrMockUnknownName
	}
	if name == "Item" && p.state.items != nil && len(args) > 0 {
		index, ok := args[0].(int32)
		if !ok || index < 0 || int(index) >= len(p.state.items) {
			return hrEPointer
		}
		value = p.state.items[index]
	}
	if mockErr, ok := value.(*mockError); ok {
		return mockErr.Code
	}
	if varResult == 0 {
		return hrSOK
	}
	return mockWriteVariant(p.state, (*ole.VARIANT)(unsafe.Pointer(varResult)), value)
}

func mockWriteVariant(state *mockState, out *ole.VARIANT, value interface{}) uintptr {
	switch v := value.(type) {
	case nil:
		out.VT = ole.VT_EMPTY
		out.Val = 0
	case int32:
		out.VT = ole.VT_I4
		out.Val = int64(v)
	case int64:
		out.VT = ole.VT_I8
		out.Val = v
	case int:
		out.VT = ole.VT_INT
		out.Val = int64(v)
	case int8:
		out.VT = ole.VT_I1
		out.Val = int64(v)
	case int16:
		out.VT = ole.VT_I2
		out.Val = int64(v)
	case uint:
		out.VT = ole.VT_UINT
		out.Val = int64(v)
	case uint8:
		out.VT = ole.VT_UI1
		out.Val = int64(v)
	case uint16:
		out.VT = ole.VT_UI2
		out.Val = int64(v)
	case uint32:
		out.VT = ole.VT_UI4
		out.Val = int64(v)
	case uint64:
		out.VT = ole.VT_UI8
		out.Val = int64(v)
	case uintptr:
		out.VT = ole.VT_INT_PTR
		out.Val = int64(v)
	case bool:
		out.VT = ole.VT_BOOL
		if v {
			out.Val = 0xffff
		} else {
			out.Val = 0
		}
	case string:
		bstr := ole.SysAllocStringLen(v)
		state.bstrs = append(state.bstrs, bstr)
		out.VT = ole.VT_BSTR
		out.Val = int64(uintptr(unsafe.Pointer(bstr)))
	case float64:
		out.VT = ole.VT_R8
		out.Val = int64(math.Float64bits(v))
	case float32:
		out.VT = ole.VT_R4
		out.Val = int64(math.Float32bits(v))
	case time.Time:
		// OLE automation date: days since 1899-12-30 plus the day fraction.
		epoch := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
		date := v.UTC().Sub(epoch).Seconds() / 86400.0
		out.VT = ole.VT_DATE
		out.Val = int64(math.Float64bits(date))
	case []byte:
		array, _, _ := procSafeArrayCreateVector.Call(uintptr(ole.VT_UI1), 0, uintptr(len(v)))
		if array == 0 {
			return hrEPointer
		}
		var data uintptr
		ret, _, _ := procSafeArrayAccessData.Call(array, uintptr(unsafe.Pointer(&data)))
		if ret != 0 || data == 0 {
			_, _, _ = procSafeArrayDestroy.Call(array)
			return ret
		}
		copy(unsafe.Slice((*byte)(unsafe.Pointer(data)), len(v)), v)
		_, _, _ = procSafeArrayUnaccessData.Call(array)
		state.arrays = append(state.arrays, array)
		out.VT = ole.VT_ARRAY | ole.VT_UI1
		out.Val = int64(array)
	case *mockDispatch:
		out.VT = ole.VT_DISPATCH
		out.Val = int64(uintptr(unsafe.Pointer(v)))
	case *ole.IDispatch:
		out.VT = ole.VT_DISPATCH
		out.Val = int64(uintptr(unsafe.Pointer(v)))
	case *ole.IUnknown:
		out.VT = ole.VT_UNKNOWN
		out.Val = int64(uintptr(unsafe.Pointer(v)))
	default:
		return hrMockNotImpl
	}
	return hrSOK
}

// mockLockdown is a minimal IUnknown-based mock whose vtable slot 3 is
// LockDown (instead of IDispatch's GetTypeInfoCount), matching the
// IUpdateLockdown interface layout.
type mockLockdownVtbl struct {
	pQueryInterface uintptr
	pAddRef         uintptr
	pRelease        uintptr
	pLockDown       uintptr
}

type mockLockdown struct {
	lpVtbl *mockLockdownVtbl
	ref    int32
	flags  []int32
	hr     uintptr
}

var (
	mockLockdownOnce    sync.Once
	mockLockdownVtblPtr *mockLockdownVtbl
	mockLockdownKeep    []*mockLockdown
)

func newMockLockdown(hr uintptr) *mockLockdown {
	mockLockdownOnce.Do(func() {
		mockLockdownVtblPtr = &mockLockdownVtbl{
			pQueryInterface: syscall.NewCallback(mockLockdownQueryInterface),
			pAddRef:         syscall.NewCallback(mockLockdownAddRef),
			pRelease:        syscall.NewCallback(mockLockdownRelease),
			pLockDown:       syscall.NewCallback(mockLockdownLockDown),
		}
	})
	m := &mockLockdown{lpVtbl: mockLockdownVtblPtr, ref: 1, hr: hr}
	mockLockdownKeep = append(mockLockdownKeep, m)
	return m
}

func (m *mockLockdown) unknown() *ole.IUnknown {
	return (*ole.IUnknown)(unsafe.Pointer(m))
}

func mockLockdownQueryInterface(this, iid, ppvObject uintptr) uintptr {
	if ppvObject == 0 {
		return hrEPointer
	}
	out := (*uintptr)(unsafe.Pointer(ppvObject))
	if iid == 0 {
		*out = 0
		return hrENoInterface
	}
	guid := (*ole.GUID)(unsafe.Pointer(iid))
	if ole.IsEqualGUID(guid, ole.IID_IUnknown) || ole.IsEqualGUID(guid, iidIUpdateLockdown) {
		p := (*mockLockdown)(unsafe.Pointer(this))
		atomic.AddInt32(&p.ref, 1)
		*out = this
		return hrSOK
	}
	*out = 0
	return hrENoInterface
}

func mockLockdownAddRef(this uintptr) uintptr {
	p := (*mockLockdown)(unsafe.Pointer(this))
	return uintptr(uint32(atomic.AddInt32(&p.ref, 1)))
}

func mockLockdownRelease(this uintptr) uintptr {
	p := (*mockLockdown)(unsafe.Pointer(this))
	return uintptr(uint32(atomic.AddInt32(&p.ref, -1)))
}

func mockLockdownLockDown(this, flags uintptr) uintptr {
	p := (*mockLockdown)(unsafe.Pointer(this))
	p.flags = append(p.flags, int32(flags))
	return p.hr
}

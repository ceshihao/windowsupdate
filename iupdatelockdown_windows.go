//go:build windows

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
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
)

// LockDown restricts access to the update session. flags is a combination of
// UpdateLockdownOption values.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iupdatelockdown-lockdown
func (iUpdateLockdown *IUpdateLockdown) LockDown(flags int32) error {
	ptr := unsafe.Pointer(iUpdateLockdown.unknown)
	vtbl := *(*uintptr)(ptr)
	// IUnknown vtable slots: 0 QueryInterface, 1 AddRef, 2 Release;
	// IUpdateLockdown adds LockDown at slot 3.
	lockDownProc := *(*uintptr)(unsafe.Pointer(vtbl + 3*unsafe.Sizeof(uintptr(0))))
	hr, _, _ := syscall.SyscallN(lockDownProc, uintptr(ptr), uintptr(flags))
	if hr != 0 {
		return ole.NewError(hr)
	}
	return nil
}

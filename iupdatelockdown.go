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
	"unsafe"

	"github.com/go-ole/go-ole"
)

// IUpdateLockdown restricts the functionality of an update session obtained
// from a website. It derives from IUnknown, not IDispatch.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nn-wuapi-iupdatelockdown
type IUpdateLockdown struct {
	unknown *ole.IUnknown
}

var iidIUpdateLockdown = ole.NewGUID("{a976c28d-75a1-42aa-94ae-8af8b872089a}")

func toIUpdateLockdown(unknown *ole.IUnknown) (*IUpdateLockdown, error) {
	if unknown == nil {
		return nil, nil
	}
	return &IUpdateLockdown{unknown: unknown}, nil
}

// UpdateLockdown queries the update session for the IUpdateLockdown interface.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nn-wuapi-iupdatelockdown
func (iUpdateSession *IUpdateSession) UpdateLockdown() (*IUpdateLockdown, error) {
	// go-ole's QueryInterface returns the raw interface pointer typed as
	// *IDispatch regardless of the requested IID; IUpdateLockdown only uses
	// the IUnknown portion of the vtable, so cast it back to *IUnknown.
	disp, err := iUpdateSession.disp.QueryInterface(iidIUpdateLockdown)
	if err != nil {
		return nil, err
	}
	return toIUpdateLockdown((*ole.IUnknown)(unsafe.Pointer(disp)))
}

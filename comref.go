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
	"github.com/go-ole/go-ole"
)

// comUnknown is the part of *ole.IUnknown needed to obtain an IDispatch from a
// newly created COM object. It keeps the ownership rule below testable without
// a live COM apartment.
type comUnknown interface {
	QueryInterface(iid *ole.GUID) (*ole.IDispatch, error)
	Release() int32
}

// dispatchFromUnknown queries IDispatch from the reference returned by
// CreateObject/CreateInstance and releases that creation reference, so the
// caller owns exactly one reference (the returned IDispatch). QueryInterface
// adds its own reference, so keeping the creation reference would leak the
// object for the lifetime of the COM apartment.
func dispatchFromUnknown(unknown comUnknown) (*ole.IDispatch, error) {
	defer unknown.Release()
	return unknown.QueryInterface(ole.IID_IDispatch)
}

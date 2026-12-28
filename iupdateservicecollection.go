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
	"github.com/go-ole/go-ole/oleutil"
)

// IUpdateServiceCollection represents a read-only collection of update
// services registered with the Windows Update Agent.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nn-wuapi-iupdateservicecollection
type IUpdateServiceCollection struct {
	disp  *ole.IDispatch
	Count int32
}

func toIUpdateServiceCollection(disp *ole.IDispatch) (*IUpdateServiceCollection, error) {
	if disp == nil {
		return nil, nil
	}
	count, err := toInt32Err(oleutil.GetProperty(disp, "Count"))
	if err != nil {
		return nil, err
	}
	return &IUpdateServiceCollection{disp: disp, Count: count}, nil
}

// Item gets an update service from the collection at the specified index.
func (c *IUpdateServiceCollection) Item(index int32) (*IUpdateService, error) {
	itemDisp, err := toIDispatchErr(oleutil.GetProperty(c.disp, "Item", index))
	if err != nil {
		return nil, err
	}
	return toIUpdateService(itemDisp)
}

// ToSlice converts the collection to a Go slice.
func (c *IUpdateServiceCollection) ToSlice() ([]*IUpdateService, error) {
	result := make([]*IUpdateService, c.Count)
	for i := int32(0); i < c.Count; i++ {
		service, err := c.Item(i)
		if err != nil {
			return nil, err
		}
		result[i] = service
	}
	return result, nil
}

// NewEnum returns an IUnknown enumerator for the collection.
func (c *IUpdateServiceCollection) NewEnum() (*ole.IUnknown, error) {
	result, err := oleutil.GetProperty(c.disp, "_NewEnum")
	if err != nil {
		return nil, err
	}
	return result.ToIUnknown(), nil
}

// GetDispatch returns the underlying IDispatch for use with other WUA methods.
func (c *IUpdateServiceCollection) GetDispatch() *ole.IDispatch {
	return c.disp
}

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

// IWindowsDriverUpdateEntryCollection represents a read-only collection of
// Windows driver update entries.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nn-wuapi-iwindowsdriverupdateentrycollection
type IWindowsDriverUpdateEntryCollection struct {
	disp  *ole.IDispatch
	Count int32
}

func toIWindowsDriverUpdateEntryCollection(disp *ole.IDispatch) (*IWindowsDriverUpdateEntryCollection, error) {
	if disp == nil {
		return nil, nil
	}
	count, err := toInt32Err(oleutil.GetProperty(disp, "Count"))
	if err != nil {
		return nil, err
	}
	return &IWindowsDriverUpdateEntryCollection{disp: disp, Count: count}, nil
}

// Item gets a driver update entry from the collection at the specified index.
func (c *IWindowsDriverUpdateEntryCollection) Item(index int32) (*IWindowsDriverUpdateEntry, error) {
	itemDisp, err := toIDispatchErr(oleutil.GetProperty(c.disp, "Item", index))
	if err != nil {
		return nil, err
	}
	return toIWindowsDriverUpdateEntry(itemDisp)
}

// ToSlice converts the collection to a Go slice.
func (c *IWindowsDriverUpdateEntryCollection) ToSlice() ([]*IWindowsDriverUpdateEntry, error) {
	result := make([]*IWindowsDriverUpdateEntry, c.Count)
	for i := int32(0); i < c.Count; i++ {
		entry, err := c.Item(i)
		if err != nil {
			return nil, err
		}
		result[i] = entry
	}
	return result, nil
}

// NewEnum returns an IUnknown enumerator for the collection.
func (c *IWindowsDriverUpdateEntryCollection) NewEnum() (*ole.IUnknown, error) {
	result, err := oleutil.GetProperty(c.disp, "_NewEnum")
	if err != nil {
		return nil, err
	}
	return result.ToIUnknown(), nil
}

// GetDispatch returns the underlying IDispatch for use with other WUA methods.
func (c *IWindowsDriverUpdateEntryCollection) GetDispatch() *ole.IDispatch {
	return c.disp
}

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
	"github.com/go-ole/go-ole/oleutil"
)

// IUpdateEx exposes the extended property members of an update (IUpdateEx,
// which derives from IUpdate5).
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nn-wuapi-iupdateex
type IUpdateEx struct {
	*IUpdate
}

// ToUpdateEx exposes the IUpdateEx members of the update. The extended
// property methods return an error on Windows Update Agents that do not
// support IUpdateEx.
func (iUpdate *IUpdate) ToUpdateEx() *IUpdateEx {
	return &IUpdateEx{IUpdate: iUpdate}
}

// GetExtendedStaticProperty returns the value of an extended static property
// of the update.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iupdateex-getextendedstaticproperty
func (iUpdateEx *IUpdateEx) GetExtendedStaticProperty(propertyName string) (interface{}, error) {
	result, err := oleutil.GetProperty(iUpdateEx.disp, "ExtendedStaticProperty", propertyName)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return result.Value(), nil
}

// EvaluateExtendedDynamicProperty evaluates an extended dynamic property of
// the update and returns its value.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iupdateex-evaluateextendeddynamicproperty
func (iUpdateEx *IUpdateEx) EvaluateExtendedDynamicProperty(propertyName string) (interface{}, error) {
	result, err := oleutil.CallMethod(iUpdateEx.disp, "EvaluateExtendedDynamicProperty", propertyName)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return result.Value(), nil
}

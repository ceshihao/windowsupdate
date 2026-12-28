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

import "testing"

func TestIUpdateException_StructureFields(t *testing.T) {
	exception := &IUpdateException{
		Context: UpdateExceptionContextUecGeneral,
		HResult: -2147024891, // int32 representation of 0x80070005 (E_ACCESSDENIED)
		Message: "Access denied",
	}
	// WUA declares HResult as LONG (int32); this assignment must compile.
	var hresult int32 = exception.HResult
	if exception.Context != UpdateExceptionContextUecGeneral {
		t.Errorf("Context not set correctly")
	}
	if hresult != -2147024891 {
		t.Errorf("HResult not set correctly, got %d", exception.HResult)
	}
	if exception.Message != "Access denied" {
		t.Errorf("Message not set correctly, got %s", exception.Message)
	}
}

func TestToIUpdateException_NilDispatch(t *testing.T) {
	defer func() {
		_ = recover()
	}()

	result, err := toIUpdateException(nil)
	if err == nil && result != nil {
		t.Errorf("expected error or panic for nil dispatch, got result=%v, err=%v", result, err)
	}
}

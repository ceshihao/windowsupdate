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
	"errors"
	"testing"

	"github.com/go-ole/go-ole"
)

// fakeUnknown records QueryInterface/Release calls so the ownership rule for
// freshly created COM objects can be checked on any platform: CreateObject
// returns one reference, QueryInterface adds another, so the creation
// reference must be released exactly once.
type fakeUnknown struct {
	disp     *ole.IDispatch
	err      error
	qiCalls  int
	qiIID    *ole.GUID
	releases int
}

func (f *fakeUnknown) QueryInterface(iid *ole.GUID) (*ole.IDispatch, error) {
	f.qiCalls++
	f.qiIID = iid
	return f.disp, f.err
}

func (f *fakeUnknown) Release() int32 {
	f.releases++
	return int32(1 - f.releases)
}

var _ comUnknown = (*ole.IUnknown)(nil)

func TestDispatchFromUnknown_ReleasesCreationReference(t *testing.T) {
	want := &ole.IDispatch{}
	f := &fakeUnknown{disp: want}

	disp, err := dispatchFromUnknown(f)
	if err != nil {
		t.Fatalf("dispatchFromUnknown error: %v", err)
	}
	if disp != want {
		t.Fatalf("dispatchFromUnknown disp = %v, want %v", disp, want)
	}
	if f.qiCalls != 1 || f.qiIID != ole.IID_IDispatch {
		t.Fatalf("QueryInterface calls = %d, iid = %v", f.qiCalls, f.qiIID)
	}
	if f.releases != 1 {
		t.Fatalf("creation reference released %d times, want 1", f.releases)
	}
}

func TestDispatchFromUnknown_ReleasesCreationReferenceOnQueryInterfaceError(t *testing.T) {
	wantErr := errors.New("no such interface")
	f := &fakeUnknown{err: wantErr}

	disp, err := dispatchFromUnknown(f)
	if !errors.Is(err, wantErr) {
		t.Fatalf("dispatchFromUnknown error = %v, want %v", err, wantErr)
	}
	if disp != nil {
		t.Fatalf("dispatchFromUnknown disp = %v, want nil", disp)
	}
	if f.releases != 1 {
		t.Fatalf("creation reference released %d times, want 1", f.releases)
	}
}

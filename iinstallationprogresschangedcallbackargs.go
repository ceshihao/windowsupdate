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

// IInstallationProgressChangedCallbackArgs contains the progress information
// passed to IInstallationProgressChangedCallback.Invoke.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nn-wuapi-iinstallationprogresschangedcallbackargs
type IInstallationProgressChangedCallbackArgs struct {
	disp     *ole.IDispatch
	Progress *IInstallationProgress
}

func toIInstallationProgressChangedCallbackArgs(disp *ole.IDispatch) (*IInstallationProgressChangedCallbackArgs, error) {
	if disp == nil {
		return nil, nil
	}
	args := &IInstallationProgressChangedCallbackArgs{disp: disp}

	progressDisp, err := toIDispatchErr(oleutil.GetProperty(disp, "Progress"))
	if err != nil {
		return nil, err
	}
	if progressDisp != nil {
		if args.Progress, err = toIInstallationProgress(progressDisp); err != nil {
			return nil, err
		}
	}

	return args, nil
}

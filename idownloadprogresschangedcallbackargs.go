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

// IDownloadProgressChangedCallbackArgs contains the progress information
// passed to IDownloadProgressChangedCallback.Invoke.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nn-wuapi-idownloadprogresschangedcallbackargs
type IDownloadProgressChangedCallbackArgs struct {
	disp     *ole.IDispatch
	Progress *IDownloadProgress
}

func toIDownloadProgressChangedCallbackArgs(disp *ole.IDispatch) (*IDownloadProgressChangedCallbackArgs, error) {
	if disp == nil {
		return nil, nil
	}
	args := &IDownloadProgressChangedCallbackArgs{disp: disp}

	progressDisp, err := toIDispatchErr(oleutil.GetProperty(disp, "Progress"))
	if err != nil {
		return nil, err
	}
	if progressDisp != nil {
		if args.Progress, err = toIDownloadProgress(progressDisp); err != nil {
			return nil, err
		}
	}

	return args, nil
}

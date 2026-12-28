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

// IInstallationAgent records the result of an update installation performed
// outside the Windows Update Agent.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nn-wuapi-iinstallationagent
type IInstallationAgent struct {
	disp *ole.IDispatch
}

// NewInstallationAgent creates the installation agent COM object
// (CLSID 317e92fc-1679-46fd-a0b5-f08914dd8623).
func NewInstallationAgent() (*IInstallationAgent, error) {
	unknown, err := ole.CreateInstance(ole.NewGUID("{317e92fc-1679-46fd-a0b5-f08914dd8623}"), ole.IID_IUnknown)
	if err != nil {
		return nil, err
	}
	disp, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return nil, err
	}
	return &IInstallationAgent{disp: disp}, nil
}

func toIInstallationAgent(disp *ole.IDispatch) (*IInstallationAgent, error) {
	if disp == nil {
		return nil, nil
	}
	return &IInstallationAgent{disp: disp}, nil
}

// RecordInstallationResult records the result of an update installation.
// extendedReportingData may be nil.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iinstallationagent-recordinstallationresult
func (iInstallationAgent *IInstallationAgent) RecordInstallationResult(installationResultCookie string, hresult int32, extendedReportingData *IStringCollection) error {
	var dataDisp *ole.IDispatch
	if extendedReportingData != nil {
		dataDisp = extendedReportingData.disp
	}
	_, err := oleutil.CallMethod(iInstallationAgent.disp, "RecordInstallationResult", installationResultCookie, hresult, dataDisp)
	return err
}

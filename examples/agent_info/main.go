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

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/ceshihao/windowsupdate"
	"github.com/go-ole/go-ole"
)

func main() {
	var showJSON = flag.Bool("json", false, "Print agent and system information as JSON")
	flag.Parse()

	if err := runAgentInfo(*showJSON); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

type agentReport struct {
	APIVersion      string `json:"apiVersion"`
	ProductVersion  string `json:"productVersion"`
	RebootRequired  bool   `json:"rebootRequired"`
	HardwareSupport string `json:"hardwareSupportLink,omitempty"`
}

func runAgentInfo(showJSON bool) error {
	ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED|ole.COINIT_SPEED_OVER_MEMORY)
	defer ole.CoUninitialize()

	agentInfo, err := windowsupdate.NewWindowsUpdateAgentInfo()
	if err != nil {
		return err
	}
	major, err := agentInfo.GetApiMajorVersion()
	if err != nil {
		return err
	}
	minor, err := agentInfo.GetApiMinorVersion()
	if err != nil {
		return err
	}
	productVersion, err := agentInfo.GetProductVersionString()
	if err != nil {
		return err
	}

	systemInfo, err := windowsupdate.NewSystemInformation()
	if err != nil {
		return err
	}

	report := agentReport{
		APIVersion:      fmt.Sprintf("%d.%d", major, minor),
		ProductVersion:  productVersion,
		RebootRequired:  systemInfo.RebootRequired,
		HardwareSupport: systemInfo.OemHardwareSupportLink,
	}
	if showJSON {
		return printJSON(report)
	}

	fmt.Printf("WUA API version:      %s\n", report.APIVersion)
	fmt.Printf("WUA product version:  %s\n", report.ProductVersion)
	fmt.Printf("Reboot required:      %v\n", report.RebootRequired)
	fmt.Printf("Hardware support URL: %s\n", fallback(report.HardwareSupport, "not configured"))
	return nil
}

func fallback(value, replacement string) string {
	if value == "" {
		return replacement
	}
	return value
}

func printJSON(value interface{}) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

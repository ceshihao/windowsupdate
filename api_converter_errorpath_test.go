//go:build windows
// +build windows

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
	"reflect"
	"testing"
	"time"

	"github.com/go-ole/go-ole"
)

// The converters read a fixed set of properties and abort on the first failure,
// while properties added by newer interface versions are read best-effort.
// These tests drive that contract with the in-process mock: one property (or
// one nested object) fails at a time and the converter must either propagate
// the error without returning a half-built object, or tolerate the failure for
// an optional property.

// mockProps copies the property table a mock was built from so a test can
// replace a single property without rebuilding the surrounding object tree.
func mockProps(m *mockDispatch) map[string]interface{} {
	out := make(map[string]interface{}, len(m.state.props))
	for name, value := range m.state.props {
		out[name] = value
	}
	return out
}

func mockFail() *mockError {
	return &mockError{Code: hrMockUnknownName}
}

// conversionResultIsNil reports whether a converter returned no object. The
// converters return typed pointers and slices, so a nil result still arrives as
// a non-nil interface holding a nil value.
func conversionResultIsNil(v interface{}) bool {
	if v == nil {
		return true
	}
	switch value := reflect.ValueOf(v); value.Kind() {
	case reflect.Ptr, reflect.Slice, reflect.Map, reflect.Interface:
		return value.IsNil()
	default:
		return false
	}
}

// --- property tables the shared fixtures do not expose as builders ---

func downloadProgressProps() map[string]interface{} {
	return map[string]interface{}{
		"CurrentUpdateBytesDownloaded": int64(100),
		"CurrentUpdateBytesToDownload": int64(200),
		"CurrentUpdateDownloadPhase":   int32(2),
		"CurrentUpdateIndex":           int32(0),
		"CurrentUpdatePercentComplete": int32(50),
		"PercentComplete":              int32(25),
		"TotalBytesDownloaded":         int64(100),
		"TotalBytesToDownload":         int64(400),
	}
}

func installationProgressProps() map[string]interface{} {
	return map[string]interface{}{
		"CurrentUpdateIndex":           int32(1),
		"CurrentUpdatePercentComplete": int32(75),
		"PercentComplete":              int32(60),
	}
}

func systemInformationProps() map[string]interface{} {
	return map[string]interface{}{
		"OemHardwareSupportLink": "http://example/oem",
		"RebootRequired":         true,
	}
}

func driverUpdateEntryProps() map[string]interface{} {
	return map[string]interface{}{
		"DeviceProblemNumber": int32(0),
		"DeviceStatus":        int32(0),
		"DriverClass":         "Net",
		"DriverHardwareID":    "PCI\\VEN_8086",
		"DriverManufacturer":  "Intel",
		"DriverModel":         "Ethernet Connection",
		"DriverProvider":      "Intel Corporation",
		"DriverVerDate":       time.Date(2023, 8, 15, 0, 0, 0, 0, time.UTC),
	}
}

func automaticUpdatesResultsProps() map[string]interface{} {
	return map[string]interface{}{
		"LastInstallationSuccessDate": time.Date(2024, 2, 3, 4, 5, 6, 0, time.UTC),
		"LastSearchSuccessDate":       time.Date(2024, 2, 4, 4, 5, 6, 0, time.UTC),
	}
}

func (f *mockFixture) downloaderProps() map[string]interface{} {
	return map[string]interface{}{
		"ClientApplicationID": "downloader",
		"IsForced":            false,
		"Priority":            DownloadPriorityDpNormal,
		"Updates":             f.addItems(nil),
	}
}

func (f *mockFixture) jobProps() map[string]interface{} {
	return map[string]interface{}{
		"IsCompleted": false,
		"AsyncState":  nil,
		"Updates":     f.addItems(nil),
	}
}

func (f *mockFixture) serviceRegistrationProps() map[string]interface{} {
	return map[string]interface{}{
		"IsPendingRegistrationWithAU": false,
		"RegistrationState":           int32(3),
		"ServiceID":                   "7971f918-a847-4430-9279-4a52d1fe1167",
		"Service":                     f.add(f.serviceProps()),
	}
}

func (f *mockFixture) serviceManagerProps() map[string]interface{} {
	return map[string]interface{}{
		"Services":            f.addItems([]interface{}{f.add(f.serviceProps())}),
		"ClientApplicationID": "service-manager",
	}
}

// --- single-property failures ---

type converterPropertyCase struct {
	name     string
	base     func(*mockFixture) map[string]interface{}
	required []string
	optional []string
	convert  func(*ole.IDispatch) (interface{}, error)
}

func TestConverters_PropertyFailures(t *testing.T) {
	cases := []converterPropertyCase{
		{
			name: "IUpdate",
			base: func(f *mockFixture) map[string]interface{} { return f.updateProps() },
			required: []string{
				"AutoSelectOnWebSites", "BundledUpdates", "CanRequireSource", "Categories",
				"Deadline", "DeltaCompressedContentAvailable", "DeltaCompressedContentPreferred",
				"DeploymentAction", "Description", "DownloadContents", "DownloadPriority",
				"EulaAccepted", "EulaText", "HandlerID", "Identity", "Image",
				"InstallationBehavior", "IsBeta", "IsDownloaded", "IsHidden", "IsInstalled",
				"IsMandatory", "IsUninstallable", "KBArticleIDs", "Languages",
				"LastDeploymentChangeTime", "MaxDownloadSize", "MinDownloadSize", "MoreInfoUrls",
				"MsrcSeverity", "RecommendedCpuSpeed", "RecommendedHardDiskSpace",
				"RecommendedMemory", "ReleaseNotes", "SecurityBulletinIDs", "SupersededUpdateIDs",
				"SupportUrl", "Title", "Type", "UninstallationBehavior", "UninstallationNotes",
				"UninstallationSteps",
			},
			optional: []string{"CveIDs", "IsPresent", "RebootRequired", "BrowseOnly", "PerUser", "AutoDownload", "AutoSelection"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdate(d) },
		},
		{
			name:     "ICategory",
			base:     func(f *mockFixture) map[string]interface{} { return mockProps(f.category()) },
			required: []string{"CategoryID", "Children", "Description", "Image", "Name", "Order", "Parent", "Type", "Updates"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toICategory(d) },
		},
		{
			name:     "IUpdateIdentity",
			base:     func(f *mockFixture) map[string]interface{} { return mockProps(f.identity()) },
			required: []string{"RevisionNumber", "UpdateID"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateIdentity(d) },
		},
		{
			name:     "IImageInformation",
			base:     func(f *mockFixture) map[string]interface{} { return mockProps(f.image()) },
			required: []string{"AltText", "Height", "Source", "Width"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIImageInformation(d) },
		},
		{
			name:     "IInstallationBehavior",
			base:     func(f *mockFixture) map[string]interface{} { return mockProps(f.behavior()) },
			required: []string{"CanRequestUserInput", "Impact", "RebootBehavior", "RequiresNetworkConnectivity"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIInstallationBehavior(d) },
		},
		{
			name:     "IUpdateDownloadContent",
			base:     func(f *mockFixture) map[string]interface{} { return f.downloadContentProps() },
			required: []string{"DownloadUrl"},
			optional: []string{"IsDeltaCompressedContent"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateDownloadContent(d) },
		},
		{
			name:     "IUpdateException",
			base:     func(f *mockFixture) map[string]interface{} { return mockProps(f.exception()) },
			required: []string{"Context", "HResult", "Message"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateException(d) },
		},
		{
			name: "IUpdateHistoryEntry",
			base: func(f *mockFixture) map[string]interface{} { return f.historyEntryProps() },
			required: []string{
				"ClientApplicationID", "Date", "Description", "HResult", "Operation", "ResultCode",
				"ServerSelection", "ServiceID", "SupportUrl", "Title", "UninstallationNotes",
				"UninstallationSteps", "UnmappedResultCode", "UpdateIdentity",
			},
			optional: []string{"Categories"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateHistoryEntry(d) },
		},
		{
			name:     "IWebProxy",
			base:     func(f *mockFixture) map[string]interface{} { return mockProps(f.proxy()) },
			required: []string{"Address", "AutoDetect", "BypassList", "BypassProxyOnLocal", "ReadOnly", "UserName"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIWebProxy(d) },
		},
		{
			name:     "ISearchResult",
			base:     func(f *mockFixture) map[string]interface{} { return mockProps(f.searchResult()) },
			required: []string{"ResultCode", "RootCategories", "Updates", "Warnings"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toISearchResult(d) },
		},
		{
			name:     "IUpdateSearcher",
			base:     func(f *mockFixture) map[string]interface{} { return f.searcherProps() },
			required: []string{"CanAutomaticallyUpgradeService", "ClientApplicationID", "IncludePotentiallySupersededUpdates", "Online", "ServerSelection", "ServiceID"},
			optional: []string{"IgnoreDownloadPriority", "SearchScope"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateSearcher(d) },
		},
		{
			name:     "IUpdateSession",
			base:     func(f *mockFixture) map[string]interface{} { return f.sessionProps() },
			required: []string{"ClientApplicationID", "ReadOnly", "WebProxy"},
			optional: []string{"UserLocale"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateSession(d) },
		},
		{
			name: "IUpdateInstaller",
			base: func(f *mockFixture) map[string]interface{} { return f.installerProps() },
			required: []string{
				"AllowSourcePrompts", "ClientApplicationID", "IsBusy", "IsForced", "ForceQuiet",
				"RebootRequiredBeforeInstallation", "Updates",
			},
			optional: []string{"ParentHwnd", "ParentWindow", "AttemptCloseAppsIfNecessary"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateInstaller(d) },
		},
		{
			name:     "IUpdateDownloader",
			base:     func(f *mockFixture) map[string]interface{} { return f.downloaderProps() },
			required: []string{"ClientApplicationID", "IsForced", "Priority", "Updates"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateDownloader(d) },
		},
		{
			name: "IAutomaticUpdatesSettings",
			base: func(f *mockFixture) map[string]interface{} { return f.auSettingsProps() },
			required: []string{
				"NotificationLevel", "ReadOnly", "Required", "ScheduledInstallationDay",
				"ScheduledInstallationTime",
			},
			optional: []string{"IncludeRecommendedUpdates", "NonAdministratorsElevated", "FeaturedUpdatesEnabled"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIAutomaticUpdatesSettings(d) },
		},
		{
			name:     "IAutomaticUpdates",
			base:     func(f *mockFixture) map[string]interface{} { return map[string]interface{}{"ServiceEnabled": true} },
			required: []string{"ServiceEnabled"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIAutomaticUpdates(d) },
		},
		{
			name:     "IAutomaticUpdatesResults",
			base:     func(f *mockFixture) map[string]interface{} { return automaticUpdatesResultsProps() },
			required: []string{"LastInstallationSuccessDate", "LastSearchSuccessDate"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIAutomaticUpdatesResults(d) },
		},
		{
			name: "IUpdateService",
			base: func(f *mockFixture) map[string]interface{} { return f.serviceProps() },
			required: []string{
				"CanRegisterWithAU", "IsManaged", "IsRegisteredWithAU", "IsScanPackageService",
				"IssueDate", "ExpirationDate", "Name", "OffersWindowsUpdates", "RedirectUrls",
				"ServiceID", "ServiceUrl", "SetupPrefix",
			},
			optional: []string{"ContentValidationCert", "IsDefaultAUService"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateService(d) },
		},
		{
			name:     "IUpdateServiceRegistration",
			base:     func(f *mockFixture) map[string]interface{} { return f.serviceRegistrationProps() },
			required: []string{"IsPendingRegistrationWithAU", "RegistrationState", "ServiceID", "Service"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateServiceRegistration(d) },
		},
		{
			name:     "IDownloadResult",
			base:     func(f *mockFixture) map[string]interface{} { return mockProps(f.downloadResultMock()) },
			required: []string{"HResult", "ResultCode"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIDownloadResult(d) },
		},
		{
			name:     "IInstallationResult",
			base:     func(f *mockFixture) map[string]interface{} { return mockProps(f.installationResultMock()) },
			required: []string{"HResult", "RebootRequired", "ResultCode"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIInstallationResult(d) },
		},
		{
			name:     "IUpdateDownloadResult",
			base:     func(f *mockFixture) map[string]interface{} { return mockProps(f.downloadResultMock()) },
			required: []string{"HResult", "ResultCode"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateDownloadResult(d) },
		},
		{
			name:     "IUpdateInstallationResult",
			base:     func(f *mockFixture) map[string]interface{} { return mockProps(f.installationResultMock()) },
			required: []string{"HResult", "RebootRequired", "ResultCode"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateInstallationResult(d) },
		},
		{
			name: "IDownloadProgress",
			base: func(f *mockFixture) map[string]interface{} { return downloadProgressProps() },
			required: []string{
				"CurrentUpdateBytesDownloaded", "CurrentUpdateBytesToDownload",
				"CurrentUpdateDownloadPhase", "CurrentUpdateIndex", "CurrentUpdatePercentComplete",
				"PercentComplete", "TotalBytesDownloaded", "TotalBytesToDownload",
			},
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIDownloadProgress(d) },
		},
		{
			name:     "IInstallationProgress",
			base:     func(f *mockFixture) map[string]interface{} { return installationProgressProps() },
			required: []string{"CurrentUpdateIndex", "CurrentUpdatePercentComplete", "PercentComplete"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIInstallationProgress(d) },
		},
		{
			name:     "ISystemInformation",
			base:     func(f *mockFixture) map[string]interface{} { return systemInformationProps() },
			required: []string{"OemHardwareSupportLink", "RebootRequired"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toISystemInformation(d) },
		},
		{
			name:     "IWindowsDriverUpdateEntry",
			base:     func(f *mockFixture) map[string]interface{} { return driverUpdateEntryProps() },
			required: []string{"DeviceProblemNumber", "DeviceStatus", "DriverClass", "DriverHardwareID", "DriverManufacturer", "DriverModel", "DriverProvider", "DriverVerDate"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIWindowsDriverUpdateEntry(d) },
		},
		{
			name:     "ISearchJob",
			base:     func(f *mockFixture) map[string]interface{} { return map[string]interface{}{"IsCompleted": false} },
			required: []string{"IsCompleted"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toISearchJob(d) },
		},
		{
			name:     "IDownloadJob",
			base:     func(f *mockFixture) map[string]interface{} { return f.jobProps() },
			required: []string{"IsCompleted", "Updates"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIDownloadJob(d) },
		},
		{
			name:     "IInstallationJob",
			base:     func(f *mockFixture) map[string]interface{} { return f.jobProps() },
			required: []string{"IsCompleted", "Updates"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIInstallationJob(d) },
		},
		{
			name: "IDownloadProgressChangedCallbackArgs",
			base: func(f *mockFixture) map[string]interface{} {
				return map[string]interface{}{"Progress": f.add(downloadProgressProps())}
			},
			required: []string{"Progress"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIDownloadProgressChangedCallbackArgs(d) },
		},
		{
			name: "IInstallationProgressChangedCallbackArgs",
			base: func(f *mockFixture) map[string]interface{} {
				return map[string]interface{}{"Progress": f.add(installationProgressProps())}
			},
			required: []string{"Progress"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIInstallationProgressChangedCallbackArgs(d) },
		},
		{
			name: "IStringCollection",
			base: func(f *mockFixture) map[string]interface{} {
				return map[string]interface{}{"Count": int32(1), "ReadOnly": false}
			},
			required: []string{"Count", "ReadOnly"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIStringCollection(d) },
		},
		{
			name: "IUpdateCollection",
			base: func(f *mockFixture) map[string]interface{} {
				return map[string]interface{}{"Count": int32(1), "ReadOnly": false}
			},
			required: []string{"Count", "ReadOnly"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateCollection2(d) },
		},
		{
			name:     "ICategoryCollection",
			base:     func(f *mockFixture) map[string]interface{} { return map[string]interface{}{"Count": int32(1)} },
			required: []string{"Count"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toICategoryCollection(d) },
		},
		{
			name:     "IUpdateDownloadContentCollection",
			base:     func(f *mockFixture) map[string]interface{} { return map[string]interface{}{"Count": int32(1)} },
			required: []string{"Count"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateDownloadContentCollection(d) },
		},
		{
			name:     "IUpdateExceptionCollection",
			base:     func(f *mockFixture) map[string]interface{} { return map[string]interface{}{"Count": int32(1)} },
			required: []string{"Count"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateExceptionCollection(d) },
		},
		{
			name:     "IUpdateHistoryEntryCollection",
			base:     func(f *mockFixture) map[string]interface{} { return map[string]interface{}{"Count": int32(1)} },
			required: []string{"Count"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateHistoryEntryCollection(d) },
		},
		{
			name:     "IUpdateServiceCollection",
			base:     func(f *mockFixture) map[string]interface{} { return map[string]interface{}{"Count": int32(1)} },
			required: []string{"Count"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIUpdateServiceCollection(d) },
		},
		{
			name:     "IWindowsDriverUpdateEntryCollection",
			base:     func(f *mockFixture) map[string]interface{} { return map[string]interface{}{"Count": int32(1)} },
			required: []string{"Count"},
			convert:  func(d *ole.IDispatch) (interface{}, error) { return toIWindowsDriverUpdateEntryCollection(d) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, prop := range tc.required {
				t.Run("fails_"+prop, func(t *testing.T) {
					f := &mockFixture{}
					defer f.cleanup()
					props := tc.base(f)
					props[prop] = mockFail()
					got, err := tc.convert(f.add(props).dispatch())
					if err == nil {
						t.Fatalf("%s must fail when %s fails, got %+v", tc.name, prop, got)
					}
					if !conversionResultIsNil(got) {
						t.Errorf("%s returned a partial object alongside the error: %+v", tc.name, got)
					}
				})
			}
			for _, prop := range tc.optional {
				t.Run("tolerates_"+prop, func(t *testing.T) {
					f := &mockFixture{}
					defer f.cleanup()
					props := tc.base(f)
					props[prop] = mockFail()
					got, err := tc.convert(f.add(props).dispatch())
					if err != nil {
						t.Fatalf("%s must tolerate a failing %s: %v", tc.name, prop, err)
					}
					if conversionResultIsNil(got) {
						t.Fatalf("%s returned no object for a tolerated %s failure", tc.name, prop)
					}
				})
			}
		})
	}
}

// --- nil dispatch and recursion limit ---

func TestConverters_NilDispatch(t *testing.T) {
	cases := []struct {
		name    string
		convert func(*ole.IDispatch) (interface{}, error)
	}{
		{"IUpdate", func(d *ole.IDispatch) (interface{}, error) { return toIUpdate(d) }},
		{"IUpdatesIdentities", func(d *ole.IDispatch) (interface{}, error) { return toIUpdatesIdentities(d) }},
		{"ICategory", func(d *ole.IDispatch) (interface{}, error) { return toICategory(d) }},
		{"IUpdateService", func(d *ole.IDispatch) (interface{}, error) { return toIUpdateService(d) }},
		{"IUpdateServices", func(d *ole.IDispatch) (interface{}, error) { return toIUpdateServices(d) }},
		{"IUpdateServiceManager", func(d *ole.IDispatch) (interface{}, error) { return toIUpdateServiceManager(d) }},
		{"IUpdateServiceRegistration", func(d *ole.IDispatch) (interface{}, error) { return toIUpdateServiceRegistration(d) }},
		{"IDownloadProgress", func(d *ole.IDispatch) (interface{}, error) { return toIDownloadProgress(d) }},
		{"IInstallationProgress", func(d *ole.IDispatch) (interface{}, error) { return toIInstallationProgress(d) }},
		{"IUpdateInstallationResult", func(d *ole.IDispatch) (interface{}, error) { return toIUpdateInstallationResult(d) }},
		{"IAutomaticUpdatesResults", func(d *ole.IDispatch) (interface{}, error) { return toIAutomaticUpdatesResults(d) }},
		{"IStringCollection", func(d *ole.IDispatch) (interface{}, error) { return toIStringCollection(d) }},
		{"IUpdateCollection", func(d *ole.IDispatch) (interface{}, error) { return toIUpdateCollection2(d) }},
		{"ICategoryCollection", func(d *ole.IDispatch) (interface{}, error) { return toICategoryCollection(d) }},
		{"IUpdateDownloadContentCollection", func(d *ole.IDispatch) (interface{}, error) { return toIUpdateDownloadContentCollection(d) }},
		{"IUpdateExceptionCollection", func(d *ole.IDispatch) (interface{}, error) { return toIUpdateExceptionCollection(d) }},
		{"IUpdateHistoryEntryCollection", func(d *ole.IDispatch) (interface{}, error) { return toIUpdateHistoryEntryCollection(d) }},
		{"IUpdateServiceCollection", func(d *ole.IDispatch) (interface{}, error) { return toIUpdateServiceCollection(d) }},
		{"IWindowsDriverUpdateEntryCollection", func(d *ole.IDispatch) (interface{}, error) { return toIWindowsDriverUpdateEntryCollection(d) }},
		{"IWindowsDriverUpdateEntry", func(d *ole.IDispatch) (interface{}, error) { return toIWindowsDriverUpdateEntry(d) }},
		{"IWindowsDriverUpdateEntries", func(d *ole.IDispatch) (interface{}, error) { return toIWindowsDriverUpdateEntries(d) }},
		{"ISearchJob", func(d *ole.IDispatch) (interface{}, error) { return toISearchJob(d) }},
		{"IDownloadJob", func(d *ole.IDispatch) (interface{}, error) { return toIDownloadJob(d) }},
		{"IInstallationJob", func(d *ole.IDispatch) (interface{}, error) { return toIInstallationJob(d) }},
		{"IInstallationAgent", func(d *ole.IDispatch) (interface{}, error) { return toIInstallationAgent(d) }},
		{"IDownloadProgressChangedCallbackArgs", func(d *ole.IDispatch) (interface{}, error) { return toIDownloadProgressChangedCallbackArgs(d) }},
		{"IInstallationProgressChangedCallbackArgs", func(d *ole.IDispatch) (interface{}, error) { return toIInstallationProgressChangedCallbackArgs(d) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.convert(nil)
			if err != nil || !conversionResultIsNil(got) {
				t.Fatalf("%s(nil) = %+v, err = %v; want nil, nil", tc.name, got, err)
			}
		})
	}

	lockdown, err := toIUpdateLockdown(nil)
	if err != nil || lockdown != nil {
		t.Fatalf("toIUpdateLockdown(nil) = %+v, err = %v; want nil, nil", lockdown, err)
	}
}

func TestConverters_DepthLimit(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()

	state := newConversionState()
	state.depth = maxConversionDepth

	update, err := toIUpdateWithState(f.add(f.updateProps()).dispatch(), state)
	if err != nil {
		t.Fatalf("toIUpdateWithState at depth limit error: %v", err)
	}
	if update == nil || update.GetDispatch() == nil {
		t.Fatalf("toIUpdateWithState at depth limit = %+v; want a bare object", update)
	}
	if update.Title != "" || update.Identity != nil {
		t.Fatalf("depth-limited update should carry no properties, got %+v", update)
	}

	category, err := toICategoryWithState(f.category().dispatch(), state)
	if err != nil {
		t.Fatalf("toICategoryWithState at depth limit error: %v", err)
	}
	if category == nil || category.Name != "" || category.Children != nil {
		t.Fatalf("depth-limited category should carry no properties, got %+v", category)
	}
}

// --- slice converters: Count / Item / element failures ---

func TestSliceConverters_Failures(t *testing.T) {
	cases := []struct {
		name    string
		element func(*mockFixture) *mockDispatch
		convert func(*ole.IDispatch) (interface{}, error)
		nilSafe bool
	}{
		{
			name:    "IUpdates",
			element: func(f *mockFixture) *mockDispatch { return f.add(f.updateProps()) },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIUpdates(d) },
		},
		{
			name: "IUpdatesIdentities",
			element: func(f *mockFixture) *mockDispatch {
				return f.add(map[string]interface{}{"Identity": f.identity()})
			},
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIUpdatesIdentities(d) },
			nilSafe: true,
		},
		{
			name:    "ICategories",
			element: func(f *mockFixture) *mockDispatch { return f.category() },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toICategories(d) },
		},
		{
			name:    "IUpdateHistoryEntries",
			element: func(f *mockFixture) *mockDispatch { return f.historyEntry() },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIUpdateHistoryEntries(d) },
		},
		{
			name:    "IUpdateDownloadContents",
			element: func(f *mockFixture) *mockDispatch { return f.downloadContent() },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIUpdateDownloadContents(d) },
		},
		{
			name:    "IUpdateExceptions",
			element: func(f *mockFixture) *mockDispatch { return f.exception() },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIUpdateExceptions(d) },
		},
		{
			name:    "IUpdateServices",
			element: func(f *mockFixture) *mockDispatch { return f.add(f.serviceProps()) },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIUpdateServices(d) },
			nilSafe: true,
		},
		{
			name:    "IWindowsDriverUpdateEntries",
			element: func(f *mockFixture) *mockDispatch { return f.add(driverUpdateEntryProps()) },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIWindowsDriverUpdateEntries(d) },
			nilSafe: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("CountFails", func(t *testing.T) {
				f := &mockFixture{}
				defer f.cleanup()
				coll := f.add(map[string]interface{}{"Count": mockFail()})
				if got, err := tc.convert(coll.dispatch()); err == nil || !conversionResultIsNil(got) {
					t.Fatalf("Count failure = %+v, err = %v; want nil and an error", got, err)
				}
			})
			t.Run("ItemFails", func(t *testing.T) {
				f := &mockFixture{}
				defer f.cleanup()
				coll := f.add(map[string]interface{}{"Count": int32(1), "Item": mockFail()})
				if got, err := tc.convert(coll.dispatch()); err == nil || !conversionResultIsNil(got) {
					t.Fatalf("Item failure = %+v, err = %v; want nil and an error", got, err)
				}
			})
			t.Run("ElementFails", func(t *testing.T) {
				f := &mockFixture{}
				defer f.cleanup()
				// An object answering no property at all cannot be converted.
				coll := f.addItems([]interface{}{f.add(map[string]interface{}{})})
				if got, err := tc.convert(coll.dispatch()); err == nil || !conversionResultIsNil(got) {
					t.Fatalf("element failure = %+v, err = %v; want nil and an error", got, err)
				}
			})
			t.Run("SingleElement", func(t *testing.T) {
				f := &mockFixture{}
				defer f.cleanup()
				coll := f.addItems([]interface{}{tc.element(f)})
				got, err := tc.convert(coll.dispatch())
				if err != nil || conversionResultIsNil(got) {
					t.Fatalf("valid collection = %+v, err = %v", got, err)
				}
				if length := reflect.ValueOf(got).Len(); length != 1 {
					t.Fatalf("converted %d elements; want 1", length)
				}
			})
			if tc.nilSafe {
				t.Run("NilDispatch", func(t *testing.T) {
					if got, err := tc.convert(nil); err != nil || !conversionResultIsNil(got) {
						t.Fatalf("nil collection = %+v, err = %v; want nil, nil", got, err)
					}
				})
			}
		})
	}
}

// --- nested object and child collection failures ---

type nestedFailureCase struct {
	name    string
	mutate  func(*mockFixture, map[string]interface{})
	wantErr bool
}

// childCountFails replaces a collection-valued property with a collection whose
// Count cannot be read.
func childCountFails(prop string) nestedFailureCase {
	return nestedFailureCase{
		name: prop + "_CountFails",
		mutate: func(f *mockFixture, props map[string]interface{}) {
			props[prop] = f.add(map[string]interface{}{"Count": mockFail()})
		},
		wantErr: true,
	}
}

// childItemFails replaces a collection-valued property with a collection whose
// first element cannot be read.
func childItemFails(prop string) nestedFailureCase {
	return nestedFailureCase{
		name: prop + "_ItemFails",
		mutate: func(f *mockFixture, props map[string]interface{}) {
			props[prop] = f.add(map[string]interface{}{"Count": int32(1), "Item": mockFail()})
		},
		wantErr: true,
	}
}

// childElementFails keeps the collection readable but makes its only element
// impossible to convert.
func childElementFails(prop string) nestedFailureCase {
	return nestedFailureCase{
		name: prop + "_ElementFails",
		mutate: func(f *mockFixture, props map[string]interface{}) {
			props[prop] = f.addItems([]interface{}{f.add(map[string]interface{}{})})
		},
		wantErr: true,
	}
}

// childObjectFails replaces an object-valued property with an object that
// answers no property at all.
func childObjectFails(prop string) nestedFailureCase {
	return nestedFailureCase{
		name: prop + "_ObjectFails",
		mutate: func(f *mockFixture, props map[string]interface{}) {
			props[prop] = f.add(map[string]interface{}{})
		},
		wantErr: true,
	}
}

func runNestedFailureCases(t *testing.T, base func(*mockFixture) map[string]interface{},
	convert func(*ole.IDispatch) (interface{}, error), cases []nestedFailureCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &mockFixture{}
			defer f.cleanup()
			props := base(f)
			tc.mutate(f, props)
			got, err := convert(f.add(props).dispatch())
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %+v", got)
				}
				if !conversionResultIsNil(got) {
					t.Errorf("returned a partial object alongside the error: %+v", got)
				}
				return
			}
			if err != nil || conversionResultIsNil(got) {
				t.Fatalf("expected a usable object, got %+v, err = %v", got, err)
			}
		})
	}
}

func TestToIUpdate_NestedFailures(t *testing.T) {
	cases := []nestedFailureCase{
		childCountFails("BundledUpdates"),
		childItemFails("BundledUpdates"),
		childElementFails("BundledUpdates"),
		{
			name: "BundledUpdates_IdentityFails",
			mutate: func(f *mockFixture, props map[string]interface{}) {
				props["BundledUpdates"] = f.addItems([]interface{}{
					f.add(map[string]interface{}{"Identity": f.add(map[string]interface{}{})}),
				})
			},
			wantErr: true,
		},
		{
			name: "BundledUpdates_IdentityMissing",
			mutate: func(f *mockFixture, props map[string]interface{}) {
				props["BundledUpdates"] = f.addItems([]interface{}{
					f.add(map[string]interface{}{"Identity": nil}),
				})
			},
			wantErr: false,
		},
		childCountFails("Categories"),
		childItemFails("Categories"),
		childElementFails("Categories"),
		childCountFails("DownloadContents"),
		childItemFails("DownloadContents"),
		childElementFails("DownloadContents"),
		childObjectFails("Identity"),
		childObjectFails("Image"),
		childObjectFails("InstallationBehavior"),
		childObjectFails("UninstallationBehavior"),
	}
	for _, prop := range []string{"KBArticleIDs", "Languages", "MoreInfoUrls", "SecurityBulletinIDs", "SupersededUpdateIDs", "UninstallationSteps"} {
		cases = append(cases, childCountFails(prop), childItemFails(prop))
	}
	runNestedFailureCases(t,
		func(f *mockFixture) map[string]interface{} { return f.updateProps() },
		func(d *ole.IDispatch) (interface{}, error) { return toIUpdate(d) },
		cases)
}

func TestToICategory_NestedFailures(t *testing.T) {
	runNestedFailureCases(t,
		func(f *mockFixture) map[string]interface{} { return mockProps(f.category()) },
		func(d *ole.IDispatch) (interface{}, error) { return toICategory(d) },
		[]nestedFailureCase{
			childCountFails("Children"),
			childItemFails("Children"),
			childElementFails("Children"),
			childObjectFails("Image"),
			childObjectFails("Parent"),
			childCountFails("Updates"),
			childItemFails("Updates"),
			childElementFails("Updates"),
		})
}

func TestConverters_NestedObjectFailures(t *testing.T) {
	cases := []struct {
		name    string
		base    func(*mockFixture) map[string]interface{}
		convert func(*ole.IDispatch) (interface{}, error)
		nested  []nestedFailureCase
	}{
		{
			name:    "IUpdateHistoryEntry",
			base:    func(f *mockFixture) map[string]interface{} { return f.historyEntryProps() },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIUpdateHistoryEntry(d) },
			nested: []nestedFailureCase{
				childObjectFails("UpdateIdentity"),
				{
					name: "Categories_Tolerated",
					mutate: func(f *mockFixture, props map[string]interface{}) {
						props["Categories"] = f.add(map[string]interface{}{"Count": mockFail()})
					},
					wantErr: false,
				},
			},
		},
		{
			name:    "IWebProxy",
			base:    func(f *mockFixture) map[string]interface{} { return mockProps(f.proxy()) },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIWebProxy(d) },
			nested:  []nestedFailureCase{childCountFails("BypassList"), childItemFails("BypassList")},
		},
		{
			name:    "IUpdateSession",
			base:    func(f *mockFixture) map[string]interface{} { return f.sessionProps() },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIUpdateSession(d) },
			nested:  []nestedFailureCase{childObjectFails("WebProxy")},
		},
		{
			name:    "ISearchResult",
			base:    func(f *mockFixture) map[string]interface{} { return mockProps(f.searchResult()) },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toISearchResult(d) },
			nested: []nestedFailureCase{
				childCountFails("RootCategories"), childItemFails("RootCategories"), childElementFails("RootCategories"),
				childCountFails("Updates"), childItemFails("Updates"), childElementFails("Updates"),
				childCountFails("Warnings"), childItemFails("Warnings"), childElementFails("Warnings"),
			},
		},
		{
			name:    "IUpdateInstaller",
			base:    func(f *mockFixture) map[string]interface{} { return f.installerProps() },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIUpdateInstaller(d) },
			nested:  []nestedFailureCase{childCountFails("Updates"), childItemFails("Updates"), childElementFails("Updates")},
		},
		{
			name:    "IUpdateDownloader",
			base:    func(f *mockFixture) map[string]interface{} { return f.downloaderProps() },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIUpdateDownloader(d) },
			nested:  []nestedFailureCase{childCountFails("Updates"), childItemFails("Updates"), childElementFails("Updates")},
		},
		{
			name:    "IUpdateServiceRegistration",
			base:    func(f *mockFixture) map[string]interface{} { return f.serviceRegistrationProps() },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIUpdateServiceRegistration(d) },
			nested:  []nestedFailureCase{childObjectFails("Service")},
		},
		{
			name:    "IDownloadJob",
			base:    func(f *mockFixture) map[string]interface{} { return f.jobProps() },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIDownloadJob(d) },
			nested:  []nestedFailureCase{childCountFails("Updates"), childItemFails("Updates"), childElementFails("Updates")},
		},
		{
			name:    "IInstallationJob",
			base:    func(f *mockFixture) map[string]interface{} { return f.jobProps() },
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIInstallationJob(d) },
			nested:  []nestedFailureCase{childCountFails("Updates"), childItemFails("Updates"), childElementFails("Updates")},
		},
		{
			name: "IDownloadProgressChangedCallbackArgs",
			base: func(f *mockFixture) map[string]interface{} {
				return map[string]interface{}{"Progress": f.add(downloadProgressProps())}
			},
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIDownloadProgressChangedCallbackArgs(d) },
			nested:  []nestedFailureCase{childObjectFails("Progress")},
		},
		{
			name: "IInstallationProgressChangedCallbackArgs",
			base: func(f *mockFixture) map[string]interface{} {
				return map[string]interface{}{"Progress": f.add(installationProgressProps())}
			},
			convert: func(d *ole.IDispatch) (interface{}, error) { return toIInstallationProgressChangedCallbackArgs(d) },
			nested:  []nestedFailureCase{childObjectFails("Progress")},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runNestedFailureCases(t, tc.base, tc.convert, tc.nested)
		})
	}
}

// IUpdateServiceManager never fails: an unreadable Services collection leaves an
// empty slice rather than nil, so callers can range over it unconditionally.
func TestToIUpdateServiceManager_ServicesUnavailable(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*mockFixture, map[string]interface{})
	}{
		{"ServicesAbsent", func(f *mockFixture, props map[string]interface{}) { delete(props, "Services") }},
		{"ServicesFails", func(f *mockFixture, props map[string]interface{}) { props["Services"] = mockFail() }},
		{"ServicesEmptyVariant", func(f *mockFixture, props map[string]interface{}) { props["Services"] = nil }},
		{"ServiceCountFails", func(f *mockFixture, props map[string]interface{}) {
			props["Services"] = f.add(map[string]interface{}{"Count": mockFail()})
		}},
		{"ServiceElementFails", func(f *mockFixture, props map[string]interface{}) {
			props["Services"] = f.addItems([]interface{}{f.add(map[string]interface{}{})})
		}},
		{"ClientApplicationIDFails", func(f *mockFixture, props map[string]interface{}) {
			props["ClientApplicationID"] = mockFail()
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &mockFixture{}
			defer f.cleanup()
			props := f.serviceManagerProps()
			tc.mutate(f, props)
			sm, err := toIUpdateServiceManager(f.add(props).dispatch())
			if err != nil || sm == nil {
				t.Fatalf("toIUpdateServiceManager = %+v, err = %v", sm, err)
			}
			if sm.Services == nil {
				t.Fatal("Services must be an empty slice, never nil")
			}
			if tc.name == "ClientApplicationIDFails" && sm.ClientApplicationID != "" {
				t.Fatalf("ClientApplicationID = %q; want empty", sm.ClientApplicationID)
			}
		})
	}
}

// ToWindowsDriverUpdate treats a missing DeviceProblemNumber as "not a driver
// update" and returns no object, while every later failure is a real error.
func TestToWindowsDriverUpdate_Failures(t *testing.T) {
	newUpdate := func(f *mockFixture, mutate func(map[string]interface{})) *IUpdate {
		props := driverUpdateEntryProps()
		props["WindowsDriverUpdateEntries"] = f.addItems([]interface{}{f.add(driverUpdateEntryProps())})
		props["RebootRequired"] = true
		props["IsPresent"] = true
		props["BrowseOnly"] = false
		props["AutoDownload"] = AutoDownloadModeAlwaysAutoDownload
		props["AutoSelection"] = AutoSelectionModeAlwaysAutoSelect
		if mutate != nil {
			mutate(props)
		}
		return &IUpdate{disp: f.add(props).dispatch()}
	}

	t.Run("NotADriverUpdate", func(t *testing.T) {
		f := &mockFixture{}
		defer f.cleanup()
		update := newUpdate(f, func(props map[string]interface{}) { props["DeviceProblemNumber"] = mockFail() })
		wdu, err := update.ToWindowsDriverUpdate()
		if err != nil || wdu != nil {
			t.Fatalf("ToWindowsDriverUpdate = %+v, err = %v; want nil, nil", wdu, err)
		}
	})

	for _, prop := range []string{"DeviceStatus", "DriverClass", "DriverHardwareID", "DriverManufacturer", "DriverModel", "DriverProvider", "DriverVerDate"} {
		t.Run("fails_"+prop, func(t *testing.T) {
			f := &mockFixture{}
			defer f.cleanup()
			update := newUpdate(f, func(props map[string]interface{}) { props[prop] = mockFail() })
			wdu, err := update.ToWindowsDriverUpdate()
			if err == nil || wdu != nil {
				t.Fatalf("ToWindowsDriverUpdate = %+v, err = %v; want nil and an error", wdu, err)
			}
		})
	}

	t.Run("EntriesUnavailable", func(t *testing.T) {
		f := &mockFixture{}
		defer f.cleanup()
		update := newUpdate(f, func(props map[string]interface{}) {
			props["WindowsDriverUpdateEntries"] = f.add(map[string]interface{}{"Count": mockFail()})
		})
		wdu, err := update.ToWindowsDriverUpdate()
		if err != nil || wdu == nil {
			t.Fatalf("ToWindowsDriverUpdate = %+v, err = %v", wdu, err)
		}
		if len(wdu.WindowsDriverUpdateEntries) != 0 {
			t.Fatalf("entries = %+v; want none", wdu.WindowsDriverUpdateEntries)
		}
	})

	t.Run("OptionalPropertiesUnavailable", func(t *testing.T) {
		f := &mockFixture{}
		defer f.cleanup()
		update := newUpdate(f, func(props map[string]interface{}) {
			for _, prop := range []string{"RebootRequired", "IsPresent", "BrowseOnly", "AutoDownload", "AutoSelection"} {
				props[prop] = mockFail()
			}
		})
		wdu, err := update.ToWindowsDriverUpdate()
		if err != nil || wdu == nil {
			t.Fatalf("ToWindowsDriverUpdate = %+v, err = %v", wdu, err)
		}
		if wdu.RebootRequired2 || wdu.IsPresent2 || wdu.BrowseOnly2 || wdu.AutoDownload2 != 0 || wdu.AutoSelection2 != 0 {
			t.Fatalf("optional driver fields should stay zero, got %+v", wdu)
		}
	})
}

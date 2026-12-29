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
	"runtime"
	"testing"
	"unsafe"

	"github.com/go-ole/go-ole"
)

// Getters, setters and methods wrap a single IDispatch call and must surface its
// HRESULT instead of silently keeping a stale field. Each case below drives one
// member of the mock into a failing HRESULT.

// failingDisp returns a mock whose only member name fails, cleaned up with the
// calling (sub)test.
func failingDisp(t *testing.T, name string) *ole.IDispatch {
	t.Helper()
	m := newMockDispatch(map[string]interface{}{name: mockFail()})
	t.Cleanup(m.cleanup)
	return m.dispatch()
}

func TestSetters_Failures(t *testing.T) {
	cases := []struct {
		name string
		prop string
		put  func(*ole.IDispatch) error
	}{
		{"IUpdate.PutIsHidden", "IsHidden", func(d *ole.IDispatch) error {
			return (&IUpdate{disp: d}).PutIsHidden(true)
		}},
		{"IUpdateSearcher.PutClientApplicationID", "ClientApplicationID", func(d *ole.IDispatch) error {
			return (&IUpdateSearcher{disp: d}).PutClientApplicationID("client")
		}},
		{"IUpdateSearcher.PutServerSelection", "ServerSelection", func(d *ole.IDispatch) error {
			return (&IUpdateSearcher{disp: d}).PutServerSelection(ServerSelectionSsDefault)
		}},
		{"IUpdateSearcher.PutServiceID", "ServiceID", func(d *ole.IDispatch) error {
			return (&IUpdateSearcher{disp: d}).PutServiceID("service-id")
		}},
		{"IUpdateSearcher.PutOnline", "Online", func(d *ole.IDispatch) error {
			return (&IUpdateSearcher{disp: d}).PutOnline(true)
		}},
		{"IUpdateSearcher.PutIncludePotentiallySupersededUpdates", "IncludePotentiallySupersededUpdates", func(d *ole.IDispatch) error {
			return (&IUpdateSearcher{disp: d}).PutIncludePotentiallySupersededUpdates(true)
		}},
		{"IUpdateSearcher.PutCanAutomaticallyUpgradeService", "CanAutomaticallyUpgradeService", func(d *ole.IDispatch) error {
			return (&IUpdateSearcher{disp: d}).PutCanAutomaticallyUpgradeService(true)
		}},
		{"IUpdateSearcher.PutIgnoreDownloadPriority", "IgnoreDownloadPriority", func(d *ole.IDispatch) error {
			return (&IUpdateSearcher{disp: d}).PutIgnoreDownloadPriority(true)
		}},
		{"IUpdateSearcher.PutSearchScope", "SearchScope", func(d *ole.IDispatch) error {
			return (&IUpdateSearcher{disp: d}).PutSearchScope(SearchScopeMachineOnly)
		}},
		{"IUpdateSession.PutClientApplicationID", "ClientApplicationID", func(d *ole.IDispatch) error {
			return (&IUpdateSession{disp: d}).PutClientApplicationID("client")
		}},
		{"IUpdateSession.PutWebProxy", "WebProxy", func(d *ole.IDispatch) error {
			return (&IUpdateSession{disp: d}).PutWebProxy(nil)
		}},
		{"IUpdateSession.PutUserLocale", "UserLocale", func(d *ole.IDispatch) error {
			return (&IUpdateSession{disp: d}).PutUserLocale(1033)
		}},
		{"IUpdateInstaller.PutAllowSourcePrompts", "AllowSourcePrompts", func(d *ole.IDispatch) error {
			return (&IUpdateInstaller{disp: d}).PutAllowSourcePrompts(true)
		}},
		{"IUpdateInstaller.PutClientApplicationID", "ClientApplicationID", func(d *ole.IDispatch) error {
			return (&IUpdateInstaller{disp: d}).PutClientApplicationID("installer")
		}},
		{"IUpdateInstaller.PutForceQuiet", "ForceQuiet", func(d *ole.IDispatch) error {
			return (&IUpdateInstaller{disp: d}).PutForceQuiet(true)
		}},
		{"IUpdateInstaller.PutIsForced", "IsForced", func(d *ole.IDispatch) error {
			return (&IUpdateInstaller{disp: d}).PutIsForced(true)
		}},
		{"IUpdateInstaller.PutParentHwnd", "ParentHwnd", func(d *ole.IDispatch) error {
			return (&IUpdateInstaller{disp: d}).PutParentHwnd(0x4242)
		}},
		{"IUpdateInstaller.PutParentWindow", "ParentWindow", func(d *ole.IDispatch) error {
			return (&IUpdateInstaller{disp: d}).PutParentWindow(nil)
		}},
		{"IUpdateInstaller.PutAttemptCloseAppsIfNecessary", "AttemptCloseAppsIfNecessary", func(d *ole.IDispatch) error {
			return (&IUpdateInstaller{disp: d}).PutAttemptCloseAppsIfNecessary(true)
		}},
		{"IUpdateDownloader.PutClientApplicationID", "ClientApplicationID", func(d *ole.IDispatch) error {
			return (&IUpdateDownloader{disp: d}).PutClientApplicationID("downloader")
		}},
		{"IUpdateDownloader.PutIsForced", "IsForced", func(d *ole.IDispatch) error {
			return (&IUpdateDownloader{disp: d}).PutIsForced(true)
		}},
		{"IUpdateDownloader.PutPriority", "Priority", func(d *ole.IDispatch) error {
			return (&IUpdateDownloader{disp: d}).PutPriority(DownloadPriorityDpHigh)
		}},
		{"IAutomaticUpdatesSettings.PutNotificationLevel", "NotificationLevel", func(d *ole.IDispatch) error {
			return (&IAutomaticUpdatesSettings{disp: d}).PutNotificationLevel(2)
		}},
		{"IAutomaticUpdatesSettings.PutScheduledInstallationDay", "ScheduledInstallationDay", func(d *ole.IDispatch) error {
			return (&IAutomaticUpdatesSettings{disp: d}).PutScheduledInstallationDay(1)
		}},
		{"IAutomaticUpdatesSettings.PutScheduledInstallationTime", "ScheduledInstallationTime", func(d *ole.IDispatch) error {
			return (&IAutomaticUpdatesSettings{disp: d}).PutScheduledInstallationTime(3)
		}},
		{"IAutomaticUpdatesSettings.PutIncludeRecommendedUpdates", "IncludeRecommendedUpdates", func(d *ole.IDispatch) error {
			return (&IAutomaticUpdatesSettings{disp: d}).PutIncludeRecommendedUpdates(true)
		}},
		{"IAutomaticUpdatesSettings.PutNonAdministratorsElevated", "NonAdministratorsElevated", func(d *ole.IDispatch) error {
			return (&IAutomaticUpdatesSettings{disp: d}).PutNonAdministratorsElevated(true)
		}},
		{"IAutomaticUpdatesSettings.PutFeaturedUpdatesEnabled", "FeaturedUpdatesEnabled", func(d *ole.IDispatch) error {
			return (&IAutomaticUpdatesSettings{disp: d}).PutFeaturedUpdatesEnabled(true)
		}},
		{"IWebProxy.PutAddress", "Address", func(d *ole.IDispatch) error {
			return (&IWebProxy{disp: d}).PutAddress("proxy.example:8080")
		}},
		{"IWebProxy.PutAutoDetect", "AutoDetect", func(d *ole.IDispatch) error {
			return (&IWebProxy{disp: d}).PutAutoDetect(true)
		}},
		{"IWebProxy.PutBypassProxyOnLocal", "BypassProxyOnLocal", func(d *ole.IDispatch) error {
			return (&IWebProxy{disp: d}).PutBypassProxyOnLocal(true)
		}},
		{"IWebProxy.PutUserName", "UserName", func(d *ole.IDispatch) error {
			return (&IWebProxy{disp: d}).PutUserName("user")
		}},
		{"IUpdateServiceManager.PutClientApplicationID", "ClientApplicationID", func(d *ole.IDispatch) error {
			return (&IUpdateServiceManager{disp: d}).PutClientApplicationID("manager")
		}},
		{"IStringCollection.PutItem", "Item", func(d *ole.IDispatch) error {
			return (&IStringCollection{disp: d, Count: 1}).PutItem(0, "value")
		}},
		{"IUpdateCollection.PutItem", "Item", func(d *ole.IDispatch) error {
			return (&IUpdateCollection{disp: d, Count: 1}).PutItem(0, &IUpdate{disp: d})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.put(failingDisp(t, tc.prop)); err == nil {
				t.Fatalf("%s must propagate a failing property write", tc.name)
			}
		})
	}
}

func TestMethods_Failures(t *testing.T) {
	cases := []struct {
		name   string
		member string
		call   func(*ole.IDispatch) error
	}{
		{"IUpdate.AcceptEula", "AcceptEula", func(d *ole.IDispatch) error {
			return (&IUpdate{disp: d}).AcceptEula()
		}},
		{"IUpdate.CopyFromCache", "CopyFromCache", func(d *ole.IDispatch) error {
			return (&IUpdate{disp: d}).CopyFromCache("C:\\cache", true)
		}},
		{"IUpdate.CopyToCache", "CopyToCache", func(d *ole.IDispatch) error {
			return (&IUpdate{disp: d}).CopyToCache(nil)
		}},
		{"IUpdateEx.GetExtendedStaticProperty", "ExtendedStaticProperty", func(d *ole.IDispatch) error {
			_, err := (&IUpdateEx{IUpdate: &IUpdate{disp: d}}).GetExtendedStaticProperty("prop")
			return err
		}},
		{"IUpdateEx.EvaluateExtendedDynamicProperty", "EvaluateExtendedDynamicProperty", func(d *ole.IDispatch) error {
			_, err := (&IUpdateEx{IUpdate: &IUpdate{disp: d}}).EvaluateExtendedDynamicProperty("prop")
			return err
		}},
		{"IInstallationAgent.RecordInstallationResult", "RecordInstallationResult", func(d *ole.IDispatch) error {
			return (&IInstallationAgent{disp: d}).RecordInstallationResult("cookie", 0, nil)
		}},
		{"IStringCollection.Item", "Item", func(d *ole.IDispatch) error {
			_, err := (&IStringCollection{disp: d, Count: 1}).Item(0)
			return err
		}},
		{"IStringCollection.ToSlice", "Item", func(d *ole.IDispatch) error {
			_, err := (&IStringCollection{disp: d, Count: 1}).ToSlice()
			return err
		}},
		{"IStringCollection.Add", "Add", func(d *ole.IDispatch) error {
			_, err := (&IStringCollection{disp: d}).Add("value")
			return err
		}},
		{"IStringCollection.Clear", "Clear", func(d *ole.IDispatch) error {
			return (&IStringCollection{disp: d, Count: 1}).Clear()
		}},
		{"IStringCollection.Insert", "Insert", func(d *ole.IDispatch) error {
			return (&IStringCollection{disp: d}).Insert(0, "value")
		}},
		{"IStringCollection.RemoveAt", "RemoveAt", func(d *ole.IDispatch) error {
			return (&IStringCollection{disp: d, Count: 1}).RemoveAt(0)
		}},
		{"IStringCollection.Copy", "Copy", func(d *ole.IDispatch) error {
			_, err := (&IStringCollection{disp: d}).Copy()
			return err
		}},
		{"IUpdateCollection.Item", "Item", func(d *ole.IDispatch) error {
			_, err := (&IUpdateCollection{disp: d, Count: 1}).Item(0)
			return err
		}},
		{"IUpdateCollection.ToSlice", "Item", func(d *ole.IDispatch) error {
			_, err := (&IUpdateCollection{disp: d, Count: 1}).ToSlice()
			return err
		}},
		{"IUpdateCollection.Add", "Add", func(d *ole.IDispatch) error {
			_, err := (&IUpdateCollection{disp: d}).Add(&IUpdate{disp: d})
			return err
		}},
		{"IUpdateCollection.Clear", "Clear", func(d *ole.IDispatch) error {
			return (&IUpdateCollection{disp: d, Count: 1}).Clear()
		}},
		{"IUpdateCollection.Insert", "Insert", func(d *ole.IDispatch) error {
			return (&IUpdateCollection{disp: d}).Insert(0, &IUpdate{disp: d})
		}},
		{"IUpdateCollection.RemoveAt", "RemoveAt", func(d *ole.IDispatch) error {
			return (&IUpdateCollection{disp: d, Count: 1}).RemoveAt(0)
		}},
		{"IUpdateCollection.Copy", "Copy", func(d *ole.IDispatch) error {
			_, err := (&IUpdateCollection{disp: d}).Copy()
			return err
		}},
		{"ICategoryCollection.Item", "Item", func(d *ole.IDispatch) error {
			_, err := (&ICategoryCollection{disp: d, Count: 1}).Item(0)
			return err
		}},
		{"ICategoryCollection.ToSlice", "Item", func(d *ole.IDispatch) error {
			_, err := (&ICategoryCollection{disp: d, Count: 1}).ToSlice()
			return err
		}},
		{"ICategoryCollection.NewEnum", "_NewEnum", func(d *ole.IDispatch) error {
			_, err := (&ICategoryCollection{disp: d, Count: 1}).NewEnum()
			return err
		}},
		{"IUpdateDownloadContentCollection.Item", "Item", func(d *ole.IDispatch) error {
			_, err := (&IUpdateDownloadContentCollection{disp: d, Count: 1}).Item(0)
			return err
		}},
		{"IUpdateDownloadContentCollection.ToSlice", "Item", func(d *ole.IDispatch) error {
			_, err := (&IUpdateDownloadContentCollection{disp: d, Count: 1}).ToSlice()
			return err
		}},
		{"IUpdateDownloadContentCollection.NewEnum", "_NewEnum", func(d *ole.IDispatch) error {
			_, err := (&IUpdateDownloadContentCollection{disp: d, Count: 1}).NewEnum()
			return err
		}},
		{"IUpdateExceptionCollection.Item", "Item", func(d *ole.IDispatch) error {
			_, err := (&IUpdateExceptionCollection{disp: d, Count: 1}).Item(0)
			return err
		}},
		{"IUpdateExceptionCollection.ToSlice", "Item", func(d *ole.IDispatch) error {
			_, err := (&IUpdateExceptionCollection{disp: d, Count: 1}).ToSlice()
			return err
		}},
		{"IUpdateExceptionCollection.NewEnum", "_NewEnum", func(d *ole.IDispatch) error {
			_, err := (&IUpdateExceptionCollection{disp: d, Count: 1}).NewEnum()
			return err
		}},
		{"IUpdateHistoryEntryCollection.Item", "Item", func(d *ole.IDispatch) error {
			_, err := (&IUpdateHistoryEntryCollection{disp: d, Count: 1}).Item(0)
			return err
		}},
		{"IUpdateHistoryEntryCollection.ToSlice", "Item", func(d *ole.IDispatch) error {
			_, err := (&IUpdateHistoryEntryCollection{disp: d, Count: 1}).ToSlice()
			return err
		}},
		{"IUpdateHistoryEntryCollection.NewEnum", "_NewEnum", func(d *ole.IDispatch) error {
			_, err := (&IUpdateHistoryEntryCollection{disp: d, Count: 1}).NewEnum()
			return err
		}},
		{"IUpdateServiceCollection.Item", "Item", func(d *ole.IDispatch) error {
			_, err := (&IUpdateServiceCollection{disp: d, Count: 1}).Item(0)
			return err
		}},
		{"IUpdateServiceCollection.ToSlice", "Item", func(d *ole.IDispatch) error {
			_, err := (&IUpdateServiceCollection{disp: d, Count: 1}).ToSlice()
			return err
		}},
		{"IUpdateServiceCollection.NewEnum", "_NewEnum", func(d *ole.IDispatch) error {
			_, err := (&IUpdateServiceCollection{disp: d, Count: 1}).NewEnum()
			return err
		}},
		{"IWindowsDriverUpdateEntryCollection.Item", "Item", func(d *ole.IDispatch) error {
			_, err := (&IWindowsDriverUpdateEntryCollection{disp: d, Count: 1}).Item(0)
			return err
		}},
		{"IWindowsDriverUpdateEntryCollection.ToSlice", "Item", func(d *ole.IDispatch) error {
			_, err := (&IWindowsDriverUpdateEntryCollection{disp: d, Count: 1}).ToSlice()
			return err
		}},
		{"IWindowsDriverUpdateEntryCollection.NewEnum", "_NewEnum", func(d *ole.IDispatch) error {
			_, err := (&IWindowsDriverUpdateEntryCollection{disp: d, Count: 1}).NewEnum()
			return err
		}},
		{"ISearchJob.CleanUp", "CleanUp", func(d *ole.IDispatch) error {
			return (&ISearchJob{disp: d}).CleanUp()
		}},
		{"ISearchJob.RequestAbort", "RequestAbort", func(d *ole.IDispatch) error {
			return (&ISearchJob{disp: d}).RequestAbort()
		}},
		{"ISearchJob.GetIsCompleted", "IsCompleted", func(d *ole.IDispatch) error {
			_, err := (&ISearchJob{disp: d}).GetIsCompleted()
			return err
		}},
		{"ISearchJob.GetAsyncState", "AsyncState", func(d *ole.IDispatch) error {
			_, err := (&ISearchJob{disp: d}).GetAsyncState()
			return err
		}},
		{"IDownloadJob.CleanUp", "CleanUp", func(d *ole.IDispatch) error {
			return (&IDownloadJob{disp: d}).CleanUp()
		}},
		{"IDownloadJob.RequestAbort", "RequestAbort", func(d *ole.IDispatch) error {
			return (&IDownloadJob{disp: d}).RequestAbort()
		}},
		{"IDownloadJob.GetIsCompleted", "IsCompleted", func(d *ole.IDispatch) error {
			_, err := (&IDownloadJob{disp: d}).GetIsCompleted()
			return err
		}},
		{"IDownloadJob.GetAsyncState", "AsyncState", func(d *ole.IDispatch) error {
			_, err := (&IDownloadJob{disp: d}).GetAsyncState()
			return err
		}},
		{"IDownloadJob.GetProgress", "GetProgress", func(d *ole.IDispatch) error {
			_, err := (&IDownloadJob{disp: d}).GetProgress()
			return err
		}},
		{"IInstallationJob.CleanUp", "CleanUp", func(d *ole.IDispatch) error {
			return (&IInstallationJob{disp: d}).CleanUp()
		}},
		{"IInstallationJob.RequestAbort", "RequestAbort", func(d *ole.IDispatch) error {
			return (&IInstallationJob{disp: d}).RequestAbort()
		}},
		{"IInstallationJob.GetIsCompleted", "IsCompleted", func(d *ole.IDispatch) error {
			_, err := (&IInstallationJob{disp: d}).GetIsCompleted()
			return err
		}},
		{"IInstallationJob.GetAsyncState", "AsyncState", func(d *ole.IDispatch) error {
			_, err := (&IInstallationJob{disp: d}).GetAsyncState()
			return err
		}},
		{"IInstallationJob.GetProgress", "GetProgress", func(d *ole.IDispatch) error {
			_, err := (&IInstallationJob{disp: d}).GetProgress()
			return err
		}},
		{"IDownloadProgress.GetUpdateResult", "GetUpdateResult", func(d *ole.IDispatch) error {
			_, err := (&IDownloadProgress{disp: d}).GetUpdateResult(0)
			return err
		}},
		{"IDownloadResult.GetUpdateResult", "GetUpdateResult", func(d *ole.IDispatch) error {
			_, err := (&IDownloadResult{disp: d}).GetUpdateResult(0)
			return err
		}},
		{"IInstallationProgress.GetUpdateResult", "GetUpdateResult", func(d *ole.IDispatch) error {
			_, err := (&IInstallationProgress{disp: d}).GetUpdateResult(0)
			return err
		}},
		{"IInstallationResult.GetUpdateResult", "GetUpdateResult", func(d *ole.IDispatch) error {
			_, err := (&IInstallationResult{disp: d}).GetUpdateResult(0)
			return err
		}},
		{"IUpdateSearcher.Search", "Search", func(d *ole.IDispatch) error {
			_, err := (&IUpdateSearcher{disp: d}).Search("IsInstalled=0")
			return err
		}},
		{"IUpdateSearcher.QueryHistory", "QueryHistory", func(d *ole.IDispatch) error {
			_, err := (&IUpdateSearcher{disp: d}).QueryHistory(0, 10)
			return err
		}},
		{"IUpdateSearcher.GetTotalHistoryCount", "GetTotalHistoryCount", func(d *ole.IDispatch) error {
			_, err := (&IUpdateSearcher{disp: d}).GetTotalHistoryCount()
			return err
		}},
		{"IUpdateSearcher.QueryHistoryAll", "GetTotalHistoryCount", func(d *ole.IDispatch) error {
			_, err := (&IUpdateSearcher{disp: d}).QueryHistoryAll()
			return err
		}},
		{"IUpdateSearcher.BeginSearch", "BeginSearch", func(d *ole.IDispatch) error {
			_, err := (&IUpdateSearcher{disp: d}).BeginSearch("IsInstalled=0")
			return err
		}},
		{"IUpdateSearcher.BeginSearchWithState", "BeginSearch", func(d *ole.IDispatch) error {
			_, err := (&IUpdateSearcher{disp: d}).BeginSearchWithState("IsInstalled=0", int32(7))
			return err
		}},
		{"IUpdateSearcher.EndSearch", "EndSearch", func(d *ole.IDispatch) error {
			_, err := (&IUpdateSearcher{disp: d}).EndSearch(&ISearchJob{disp: d})
			return err
		}},
		{"IUpdateSearcher.EscapeString", "EscapeString", func(d *ole.IDispatch) error {
			_, err := (&IUpdateSearcher{disp: d}).EscapeString("a'b")
			return err
		}},
		{"IUpdateSession.CreateUpdateDownloader", "CreateUpdateDownloader", func(d *ole.IDispatch) error {
			_, err := (&IUpdateSession{disp: d}).CreateUpdateDownloader()
			return err
		}},
		{"IUpdateSession.CreateUpdateInstaller", "CreateUpdateInstaller", func(d *ole.IDispatch) error {
			_, err := (&IUpdateSession{disp: d}).CreateUpdateInstaller()
			return err
		}},
		{"IUpdateSession.CreateUpdateSearcher", "CreateUpdateSearcher", func(d *ole.IDispatch) error {
			_, err := (&IUpdateSession{disp: d}).CreateUpdateSearcher()
			return err
		}},
		{"IUpdateSession.CreateUpdateServiceManager", "CreateUpdateServiceManager", func(d *ole.IDispatch) error {
			_, err := (&IUpdateSession{disp: d}).CreateUpdateServiceManager()
			return err
		}},
		{"IUpdateSession.QueryHistory", "QueryHistory", func(d *ole.IDispatch) error {
			_, err := (&IUpdateSession{disp: d}).QueryHistory("IsInstalled=1", 0, 10)
			return err
		}},
		{"IUpdateInstaller.Commit", "Commit", func(d *ole.IDispatch) error {
			return (&IUpdateInstaller{disp: d}).Commit(0)
		}},
		{"IUpdateInstaller.RunWizard", "RunWizard", func(d *ole.IDispatch) error {
			_, err := (&IUpdateInstaller{disp: d}).RunWizard("Setup")
			return err
		}},
		{"IUpdateInstaller.EndInstall", "EndInstall", func(d *ole.IDispatch) error {
			_, err := (&IUpdateInstaller{disp: d}).EndInstall(&IInstallationJob{disp: d})
			return err
		}},
		{"IUpdateInstaller.EndUninstall", "EndUninstall", func(d *ole.IDispatch) error {
			_, err := (&IUpdateInstaller{disp: d}).EndUninstall(&IInstallationJob{disp: d})
			return err
		}},
		{"IUpdateDownloader.EndDownload", "EndDownload", func(d *ole.IDispatch) error {
			_, err := (&IUpdateDownloader{disp: d}).EndDownload(&IDownloadJob{disp: d})
			return err
		}},
		{"IUpdateServiceManager.AddService", "AddService", func(d *ole.IDispatch) error {
			_, err := (&IUpdateServiceManager{disp: d}).AddService("service-id", "C:\\auth.cab")
			return err
		}},
		{"IUpdateServiceManager.AddService2", "AddService2", func(d *ole.IDispatch) error {
			_, err := (&IUpdateServiceManager{disp: d}).AddService2("service-id", 7, "C:\\auth.cab")
			return err
		}},
		{"IUpdateServiceManager.QueryServiceRegistration", "QueryServiceRegistration", func(d *ole.IDispatch) error {
			_, err := (&IUpdateServiceManager{disp: d}).QueryServiceRegistration("service-id")
			return err
		}},
		{"IUpdateServiceManager.AddScanPackageService", "AddScanPackageService", func(d *ole.IDispatch) error {
			_, err := (&IUpdateServiceManager{disp: d}).AddScanPackageService("scan", "C:\\scan.cab", 0)
			return err
		}},
		{"IUpdateServiceManager.RegisterServiceWithAU", "RegisterServiceWithAU", func(d *ole.IDispatch) error {
			return (&IUpdateServiceManager{disp: d}).RegisterServiceWithAU("service-id")
		}},
		{"IUpdateServiceManager.UnregisterServiceWithAU", "UnregisterServiceWithAU", func(d *ole.IDispatch) error {
			return (&IUpdateServiceManager{disp: d}).UnregisterServiceWithAU("service-id")
		}},
		{"IUpdateServiceManager.RemoveService", "RemoveService", func(d *ole.IDispatch) error {
			return (&IUpdateServiceManager{disp: d}).RemoveService("service-id")
		}},
		{"IUpdateServiceManager.SetOption", "SetOption", func(d *ole.IDispatch) error {
			return (&IUpdateServiceManager{disp: d}).SetOption("AllowUserSelection", int32(1))
		}},
		{"IAutomaticUpdates.DetectNow", "DetectNow", func(d *ole.IDispatch) error {
			return (&IAutomaticUpdates{disp: d}).DetectNow()
		}},
		{"IAutomaticUpdates.EnableService", "EnableService", func(d *ole.IDispatch) error {
			return (&IAutomaticUpdates{disp: d}).EnableService()
		}},
		{"IAutomaticUpdates.Pause", "Pause", func(d *ole.IDispatch) error {
			return (&IAutomaticUpdates{disp: d}).Pause()
		}},
		{"IAutomaticUpdates.Resume", "Resume", func(d *ole.IDispatch) error {
			return (&IAutomaticUpdates{disp: d}).Resume()
		}},
		{"IAutomaticUpdates.ShowSettingsDialog", "ShowSettingsDialog", func(d *ole.IDispatch) error {
			return (&IAutomaticUpdates{disp: d}).ShowSettingsDialog()
		}},
		{"IAutomaticUpdates.GetSettings", "Settings", func(d *ole.IDispatch) error {
			_, err := (&IAutomaticUpdates{disp: d}).GetSettings()
			return err
		}},
		{"IAutomaticUpdates.GetResults", "Results", func(d *ole.IDispatch) error {
			_, err := (&IAutomaticUpdates{disp: d}).GetResults()
			return err
		}},
		{"IAutomaticUpdatesSettings.Refresh", "Refresh", func(d *ole.IDispatch) error {
			return (&IAutomaticUpdatesSettings{disp: d}).Refresh()
		}},
		{"IAutomaticUpdatesSettings.Save", "Save", func(d *ole.IDispatch) error {
			return (&IAutomaticUpdatesSettings{disp: d}).Save()
		}},
		{"IAutomaticUpdatesSettings.CheckPermission", "CheckPermission", func(d *ole.IDispatch) error {
			_, err := (&IAutomaticUpdatesSettings{disp: d}).CheckPermission(0, 0)
			return err
		}},
		{"IWebProxy.SetPassword", "SetPassword", func(d *ole.IDispatch) error {
			return (&IWebProxy{disp: d}).SetPassword("secret")
		}},
		{"IWebProxy.PromptForCredentials", "PromptForCredentials", func(d *ole.IDispatch) error {
			return (&IWebProxy{disp: d}).PromptForCredentials(nil, "title")
		}},
		{"IWebProxy.PromptForCredentialsFromHwnd", "PromptForCredentialsFromHwnd", func(d *ole.IDispatch) error {
			return (&IWebProxy{disp: d}).PromptForCredentialsFromHwnd(0x4242, "title")
		}},
		{"IWindowsUpdateAgentInfo.GetInfo", "GetInfo", func(d *ole.IDispatch) error {
			_, err := (&IWindowsUpdateAgentInfo{disp: d}).GetInfo("ApiMajorVersion")
			return err
		}},
		{"IWindowsUpdateAgentInfo.GetApiMajorVersion", "GetInfo", func(d *ole.IDispatch) error {
			_, err := (&IWindowsUpdateAgentInfo{disp: d}).GetApiMajorVersion()
			return err
		}},
		{"IWindowsUpdateAgentInfo.GetApiMinorVersion", "GetInfo", func(d *ole.IDispatch) error {
			_, err := (&IWindowsUpdateAgentInfo{disp: d}).GetApiMinorVersion()
			return err
		}},
		{"IWindowsUpdateAgentInfo.GetProductVersionString", "GetInfo", func(d *ole.IDispatch) error {
			_, err := (&IWindowsUpdateAgentInfo{disp: d}).GetProductVersionString()
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(failingDisp(t, tc.member)); err == nil {
				t.Fatalf("%s must propagate a failing %s", tc.name, tc.member)
			}
		})
	}
}

// The agent version accessors accept every integer VARIANT type the agent may
// return and fall back to zero for anything else.
func TestWindowsUpdateAgentInfo_VersionTypes(t *testing.T) {
	cases := []struct {
		name  string
		value interface{}
		want  int32
	}{
		{"int32", int32(7), 7},
		{"int", int(8), 8},
		{"int64", int64(9), 9},
		{"unsupported", "not-a-number", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &mockFixture{}
			defer f.cleanup()
			info := &IWindowsUpdateAgentInfo{disp: f.add(map[string]interface{}{"GetInfo": tc.value}).dispatch()}
			if got, err := info.GetApiMajorVersion(); err != nil || got != tc.want {
				t.Fatalf("GetApiMajorVersion = %d, err = %v; want %d", got, err, tc.want)
			}
			if got, err := info.GetApiMinorVersion(); err != nil || got != tc.want {
				t.Fatalf("GetApiMinorVersion = %d, err = %v; want %d", got, err, tc.want)
			}
		})
	}

	t.Run("ProductVersionString", func(t *testing.T) {
		f := &mockFixture{}
		defer f.cleanup()
		info := &IWindowsUpdateAgentInfo{disp: f.add(map[string]interface{}{"GetInfo": "10.0.19041.1"}).dispatch()}
		if got, err := info.GetProductVersionString(); err != nil || got != "10.0.19041.1" {
			t.Fatalf("GetProductVersionString = %q, err = %v", got, err)
		}
	})
	t.Run("ProductVersionStringNotAString", func(t *testing.T) {
		f := &mockFixture{}
		defer f.cleanup()
		info := &IWindowsUpdateAgentInfo{disp: f.add(map[string]interface{}{"GetInfo": int32(10)}).dispatch()}
		if got, err := info.GetProductVersionString(); err != nil || got != "" {
			t.Fatalf("GetProductVersionString = %q, err = %v; want empty", got, err)
		}
	})
	t.Run("GetInfoValue", func(t *testing.T) {
		f := &mockFixture{}
		defer f.cleanup()
		info := &IWindowsUpdateAgentInfo{disp: f.add(map[string]interface{}{"GetInfo": int32(3)}).dispatch()}
		got, err := info.GetInfo("ApiMajorVersion")
		if err != nil || got != int32(3) {
			t.Fatalf("GetInfo = %v, err = %v; want 3", got, err)
		}
	})
}

// ParentHwnd is a window handle, which different agent versions return as
// different integer VARIANT types.
func TestToIUpdateInstaller_ParentHwndTypes(t *testing.T) {
	cases := []struct {
		name  string
		value interface{}
		want  uintptr
	}{
		{"int64", int64(0x1234), 0x1234},
		{"uint64", uint64(0x1234), 0x1234},
		{"int32", int32(0x1234), 0x1234},
		{"uint32", uint32(0x1234), 0x1234},
		{"uintptr", uintptr(0x1234), 0x1234},
		{"int", int(0x1234), 0x1234},
		{"uint", uint(0x1234), 0x1234},
		{"empty", nil, 0},
		{"unsupported", "hwnd", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &mockFixture{}
			defer f.cleanup()
			props := f.installerProps()
			props["ParentHwnd"] = tc.value
			installer, err := toIUpdateInstaller(f.add(props).dispatch())
			if err != nil {
				t.Fatalf("toIUpdateInstaller error: %v", err)
			}
			if installer.ParentHwnd != tc.want {
				t.Fatalf("ParentHwnd = %#x; want %#x", installer.ParentHwnd, tc.want)
			}
		})
	}
}

// PutParentWindow must report a QueryInterface failure instead of handing a
// bogus dispatch pointer to the agent.
func TestIUpdateInstaller_PutParentWindowUnsupportedInterface(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	installer := &IUpdateInstaller{disp: f.add(map[string]interface{}{}).dispatch()}
	// mockLockdown answers QueryInterface only for IUnknown/IUpdateLockdown.
	window := newMockLockdown(hrSOK).unknown()
	if err := installer.PutParentWindow(window); err == nil {
		t.Fatal("PutParentWindow must fail when the window does not support IDispatch")
	}
	if installer.ParentWindow != nil {
		t.Fatalf("ParentWindow = %v; want unchanged nil", installer.ParentWindow)
	}
}

// Refresh re-reads the settings after the COM call; a failing re-read must not
// leave the caller with a half-updated struct reported as success.
func TestIAutomaticUpdatesSettings_RefreshRereadFails(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	props := f.auSettingsProps()
	props["Refresh"] = nil
	props["NotificationLevel"] = mockFail()
	settings := &IAutomaticUpdatesSettings{disp: f.add(props).dispatch(), NotificationLevel: 4}
	if err := settings.Refresh(); err == nil {
		t.Fatal("Refresh must fail when the settings cannot be re-read")
	}
	if settings.NotificationLevel != 4 {
		t.Fatalf("NotificationLevel = %d; want the previous value 4", settings.NotificationLevel)
	}
}

func TestIAutomaticUpdates_EnableServiceSuccess(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	auto, err := toIAutomaticUpdates(f.add(map[string]interface{}{
		"ServiceEnabled": false,
		"EnableService":  nil,
	}).dispatch())
	if err != nil {
		t.Fatalf("toIAutomaticUpdates error: %v", err)
	}
	if auto.ServiceEnabled {
		t.Fatal("ServiceEnabled should start false")
	}
	if err := auto.EnableService(); err != nil {
		t.Fatalf("EnableService error: %v", err)
	}
	if !auto.ServiceEnabled {
		t.Fatal("EnableService must mark the service enabled")
	}
}

// CopyToCache forwards the caller's file collection, or a null dispatch when the
// original update sources should be used.
func TestIUpdate_CopyToCacheSources(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	files := f.stringColl("http://example/update.cab")
	updateMock := f.add(map[string]interface{}{"CopyToCache": nil})
	update := &IUpdate{disp: updateMock.dispatch()}

	if err := update.CopyToCache(&IStringCollection{disp: files.dispatch(), Count: 1}); err != nil {
		t.Fatalf("CopyToCache(files) error: %v", err)
	}
	if err := update.CopyToCache(nil); err != nil {
		t.Fatalf("CopyToCache(nil) error: %v", err)
	}
	calls := updateMock.methodCalls("CopyToCache")
	if len(calls) != 2 {
		t.Fatalf("recorded %d CopyToCache calls; want 2", len(calls))
	}
	if got := calls[0].Args[0]; got != uintptr(unsafe.Pointer(files)) {
		t.Fatalf("CopyToCache(files) arg = %v; want the collection pointer", got)
	}
	if got := calls[1].Args[0]; got != uintptr(0) {
		t.Fatalf("CopyToCache(nil) arg = %v; want a null pointer", got)
	}
}

// PutUpdates hands a freshly built Microsoft.Update.UpdateColl to the agent, so
// these paths need a real COM apartment. They cover both failure points: the
// collection rejects an update, and the agent rejects the collection.
func TestUpdateCollectionHandoff_Failures(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole.CoInitialize(0)
	defer ole.CoUninitialize()

	t.Run("AddRejectsForeignUpdate", func(t *testing.T) {
		f := &mockFixture{}
		defer f.cleanup()
		installer := &IUpdateInstaller{disp: f.add(map[string]interface{}{}).dispatch()}
		// The mock is an IDispatch but not an IUpdate, so the real collection
		// cannot accept it.
		foreign := &IUpdate{disp: f.add(map[string]interface{}{}).dispatch()}
		if err := installer.PutUpdates([]*IUpdate{foreign}); err == nil {
			t.Fatal("PutUpdates must fail when the collection rejects the update")
		}
		if installer.Updates != nil {
			t.Fatalf("Updates = %+v; want unchanged nil", installer.Updates)
		}
	})

	t.Run("InstallerRejectsCollection", func(t *testing.T) {
		f := &mockFixture{}
		defer f.cleanup()
		installer := &IUpdateInstaller{disp: f.add(map[string]interface{}{"Updates": mockFail()}).dispatch()}
		if err := installer.PutUpdates(nil); err == nil {
			t.Fatal("PutUpdates must propagate a failing Updates write")
		}
	})

	t.Run("DownloaderRejectsCollection", func(t *testing.T) {
		f := &mockFixture{}
		defer f.cleanup()
		downloader := &IUpdateDownloader{disp: f.add(map[string]interface{}{"Updates": mockFail()}).dispatch()}
		if err := downloader.PutUpdates(nil); err == nil {
			t.Fatal("PutUpdates must propagate a failing Updates write")
		}
	})

	t.Run("ProxyRejectsBypassList", func(t *testing.T) {
		f := &mockFixture{}
		defer f.cleanup()
		proxy := &IWebProxy{disp: f.add(map[string]interface{}{"BypassList": mockFail()}).dispatch()}
		if err := proxy.PutBypassList([]string{"localhost"}); err == nil {
			t.Fatal("PutBypassList must propagate a failing BypassList write")
		}
		if proxy.BypassList != nil {
			t.Fatalf("BypassList = %v; want unchanged nil", proxy.BypassList)
		}
	})

	// Operations that first push an empty collection and then invoke the agent.
	operations := []struct {
		name   string
		member string
		call   func(*ole.IDispatch) error
	}{
		{"Install", "Install", func(d *ole.IDispatch) error {
			_, err := (&IUpdateInstaller{disp: d}).Install(nil)
			return err
		}},
		{"Uninstall", "Uninstall", func(d *ole.IDispatch) error {
			_, err := (&IUpdateInstaller{disp: d}).Uninstall(nil)
			return err
		}},
		{"BeginInstall", "BeginInstall", func(d *ole.IDispatch) error {
			_, err := (&IUpdateInstaller{disp: d}).BeginInstall(nil)
			return err
		}},
		{"BeginUninstall", "BeginUninstall", func(d *ole.IDispatch) error {
			_, err := (&IUpdateInstaller{disp: d}).BeginUninstall(nil)
			return err
		}},
		{"Download", "Download", func(d *ole.IDispatch) error {
			_, err := (&IUpdateDownloader{disp: d}).Download(nil)
			return err
		}},
		{"Download2", "Download2", func(d *ole.IDispatch) error {
			_, err := (&IUpdateDownloader{disp: d}).Download2(nil, DownloadTypeFull)
			return err
		}},
		{"BeginDownload", "BeginDownload", func(d *ole.IDispatch) error {
			_, err := (&IUpdateDownloader{disp: d}).BeginDownload(nil)
			return err
		}},
		{"BeginDownload2", "BeginDownload2", func(d *ole.IDispatch) error {
			_, err := (&IUpdateDownloader{disp: d}).BeginDownload2(nil, DownloadTypeFull)
			return err
		}},
	}
	for _, tc := range operations {
		t.Run(tc.name, func(t *testing.T) {
			f := &mockFixture{}
			defer f.cleanup()
			if err := tc.call(f.add(map[string]interface{}{tc.member: mockFail()}).dispatch()); err == nil {
				t.Fatalf("%s must propagate a failing agent call", tc.name)
			}
		})
	}
}

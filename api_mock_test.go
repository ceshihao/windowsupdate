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
	"time"
	"unsafe"

	"github.com/go-ole/go-ole"
)

// mockFixture groups related mock objects so a single cleanup releases every
// BSTR/safearray allocated for a conversion tree.
type mockFixture struct {
	mocks []*mockDispatch
}

func (f *mockFixture) add(props map[string]interface{}) *mockDispatch {
	m := newMockDispatch(props)
	f.mocks = append(f.mocks, m)
	return m
}

func (f *mockFixture) addItems(items []interface{}) *mockDispatch {
	m := newMockDispatchItems(items)
	f.mocks = append(f.mocks, m)
	return m
}

func (f *mockFixture) cleanup() {
	for _, m := range f.mocks {
		m.cleanup()
	}
}

func (f *mockFixture) stringColl(values ...string) *mockDispatch {
	items := make([]interface{}, len(values))
	for i, v := range values {
		items[i] = v
	}
	return f.addItems(items)
}

func (f *mockFixture) identity() *mockDispatch {
	return f.add(map[string]interface{}{
		"RevisionNumber": int32(100),
		"UpdateID":       "12345678-1234-1234-1234-123456789012",
	})
}

func (f *mockFixture) image() *mockDispatch {
	return f.add(map[string]interface{}{
		"AltText": "alt",
		"Height":  int64(32),
		"Source":  "http://example/image.png",
		"Width":   int64(48),
	})
}

func (f *mockFixture) behavior() *mockDispatch {
	return f.add(map[string]interface{}{
		"CanRequestUserInput":         false,
		"Impact":                      InstallationImpactIiNormal,
		"RebootBehavior":              InstallationRebootBehaviorIrbCanRequestReboot,
		"RequiresNetworkConnectivity": true,
	})
}

func (f *mockFixture) category() *mockDispatch {
	return f.add(map[string]interface{}{
		"CategoryID":  "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
		"Children":    f.addItems(nil),
		"Description": "category description",
		"Image":       f.image(),
		"Name":        "Test Category",
		"Order":       int32(3),
		"Parent":      nil,
		"Type":        "Company",
		"Updates":     f.addItems(nil),
	})
}

func (f *mockFixture) downloadContentProps() map[string]interface{} {
	return map[string]interface{}{
		"DownloadUrl":              "http://example/update.cab",
		"IsDeltaCompressedContent": true,
	}
}

func (f *mockFixture) downloadContent() *mockDispatch {
	return f.add(f.downloadContentProps())
}

// updateProps returns the full property table required by toIUpdate,
// including the optional IUpdate2..IUpdate5 properties.
func (f *mockFixture) updateProps() map[string]interface{} {
	identity := f.identity()
	bundledHolder := f.add(map[string]interface{}{"Identity": identity})
	return map[string]interface{}{
		"AutoSelectOnWebSites":            true,
		"BundledUpdates":                  f.addItems([]interface{}{bundledHolder}),
		"CanRequireSource":                false,
		"Categories":                      f.addItems([]interface{}{f.category()}),
		"Deadline":                        nil,
		"DeltaCompressedContentAvailable": true,
		"DeltaCompressedContentPreferred": false,
		"DeploymentAction":                DeploymentActionDaInstallation,
		"Description":                     "update description",
		"DownloadContents":                f.addItems([]interface{}{f.downloadContent()}),
		"DownloadPriority":                DownloadPriorityDpNormal,
		"EulaAccepted":                    true,
		"EulaText":                        "eula text",
		"HandlerID":                       "handler-id",
		"Identity":                        identity,
		"Image":                           f.image(),
		"InstallationBehavior":            f.behavior(),
		"IsBeta":                          false,
		"IsDownloaded":                    true,
		"IsHidden":                        false,
		"IsInstalled":                     false,
		"IsMandatory":                     true,
		"IsUninstallable":                 true,
		"KBArticleIDs":                    f.stringColl("123456"),
		"Languages":                       f.stringColl("en"),
		"LastDeploymentChangeTime":        time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC),
		"MaxDownloadSize":                 int64(1024),
		"MinDownloadSize":                 int64(512),
		"MoreInfoUrls":                    f.stringColl("http://example/more"),
		"MsrcSeverity":                    "Important",
		"RecommendedCpuSpeed":             int32(1000),
		"RecommendedHardDiskSpace":        int32(100),
		"RecommendedMemory":               int32(512),
		"ReleaseNotes":                    "release notes",
		"SecurityBulletinIDs":             f.stringColl("MS24-001"),
		"SupersededUpdateIDs":             f.stringColl(),
		"SupportUrl":                      "http://example/support",
		"Title":                           "Test Update",
		"Type":                            UpdateTypeSoftware,
		"UninstallationBehavior":          f.behavior(),
		"UninstallationNotes":             "uninstall notes",
		"UninstallationSteps":             f.stringColl("step one"),
		// Optional newer-interface properties.
		"CveIDs":         f.stringColl("CVE-2024-0001"),
		"IsPresent":      true,
		"RebootRequired": true,
		"BrowseOnly":     true,
		"PerUser":        true,
		"AutoDownload":   AutoDownloadModeAlwaysAutoDownload,
		"AutoSelection":  AutoSelectionModeAlwaysAutoSelect,
	}
}

func TestToIUpdate_MockFull(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	updateMock := f.add(f.updateProps())

	update, err := toIUpdate(updateMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdate error: %v", err)
	}
	if update.Title != "Test Update" || update.Type != UpdateTypeSoftware {
		t.Fatalf("Title/Type = %q/%d", update.Title, update.Type)
	}
	if update.DeploymentAction != DeploymentActionDaInstallation || update.DownloadPriority != DownloadPriorityDpNormal {
		t.Fatalf("DeploymentAction/DownloadPriority = %d/%d", update.DeploymentAction, update.DownloadPriority)
	}
	if update.Identity == nil || update.Identity.RevisionNumber != 100 {
		t.Fatalf("Identity = %+v", update.Identity)
	}
	if len(update.BundledUpdates) != 1 || update.BundledUpdates[0] == nil || update.BundledUpdates[0].UpdateID == "" {
		t.Fatalf("BundledUpdates = %+v", update.BundledUpdates)
	}
	if len(update.Categories) != 1 || update.Categories[0].Name != "Test Category" {
		t.Fatalf("Categories = %+v", update.Categories)
	}
	if update.Categories[0].Image == nil || update.Categories[0].Image.Width != 48 {
		t.Fatalf("Category image = %+v", update.Categories[0].Image)
	}
	if len(update.DownloadContents) != 1 || update.DownloadContents[0].DownloadUrl != "http://example/update.cab" {
		t.Fatalf("DownloadContents = %+v", update.DownloadContents)
	}
	if update.InstallationBehavior == nil || update.InstallationBehavior.RebootBehavior != InstallationRebootBehaviorIrbCanRequestReboot {
		t.Fatalf("InstallationBehavior = %+v", update.InstallationBehavior)
	}
	if update.UninstallationBehavior == nil || !update.UninstallationBehavior.RequiresNetworkConnectivity {
		t.Fatalf("UninstallationBehavior = %+v", update.UninstallationBehavior)
	}
	if update.Image == nil || update.Image.Height != 32 {
		t.Fatalf("Image = %+v", update.Image)
	}
	if len(update.KBArticleIDs) != 1 || update.KBArticleIDs[0] != "123456" {
		t.Fatalf("KBArticleIDs = %v", update.KBArticleIDs)
	}
	if update.MaxDownloadSize != 1024 || update.MinDownloadSize != 512 {
		t.Fatalf("sizes = %d/%d", update.MaxDownloadSize, update.MinDownloadSize)
	}
	if update.LastDeploymentChangeTime == nil || !update.LastDeploymentChangeTime.Equal(time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)) {
		t.Fatalf("LastDeploymentChangeTime = %v", update.LastDeploymentChangeTime)
	}
	if update.Deadline != nil {
		t.Fatalf("Deadline should be nil for VT_EMPTY, got %v", update.Deadline)
	}
	if len(update.CveIDs) != 1 || !update.IsPresent || !update.RebootRequired || !update.BrowseOnly || !update.PerUser {
		t.Fatalf("IUpdate2/3/4 fields not populated: %+v", update)
	}
	if update.AutoDownload != AutoDownloadModeAlwaysAutoDownload || update.AutoSelection != AutoSelectionModeAlwaysAutoSelect {
		t.Fatalf("IUpdate5 fields = %d/%d", update.AutoDownload, update.AutoSelection)
	}
	if update.GetDispatch() == nil {
		t.Fatal("GetDispatch returned nil")
	}
}

func TestToIUpdate_MockMissingCoreProperty(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	props := f.updateProps()
	delete(props, "Title")
	updateMock := f.add(props)

	if _, err := toIUpdate(updateMock.dispatch()); err == nil {
		t.Fatal("expected error when a core property is missing")
	}
}

func TestToIUpdate_MockOptionalPropertiesAbsent(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	props := f.updateProps()
	for _, name := range []string{"CveIDs", "IsPresent", "RebootRequired", "BrowseOnly", "PerUser", "AutoDownload", "AutoSelection"} {
		delete(props, name)
	}
	updateMock := f.add(props)

	update, err := toIUpdate(updateMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdate should tolerate absent optional properties: %v", err)
	}
	if update.IsPresent || update.RebootRequired || update.BrowseOnly || update.PerUser ||
		update.AutoDownload != 0 || update.AutoSelection != 0 || len(update.CveIDs) != 0 {
		t.Fatalf("optional fields should stay zero-valued: %+v", update)
	}
}

func TestIUpdate_MockMethods(t *testing.T) {
	m := newMockDispatch(map[string]interface{}{
		"AcceptEula":    nil,
		"CopyFromCache": nil,
		"CopyToCache":   nil,
		"IsHidden":      false,
	})
	defer m.cleanup()
	update := &IUpdate{disp: m.dispatch()}

	if err := update.AcceptEula(); err != nil {
		t.Fatalf("AcceptEula error: %v", err)
	}
	if err := update.CopyFromCache("C:\\cache", true); err != nil {
		t.Fatalf("CopyFromCache error: %v", err)
	}
	calls := m.methodCalls("CopyFromCache")
	if len(calls) != 1 || len(calls[0].Args) != 2 || calls[0].Args[0] != "C:\\cache" || calls[0].Args[1] != true {
		t.Fatalf("CopyFromCache args = %+v", calls)
	}
	if err := update.CopyToCache(nil); err != nil {
		t.Fatalf("CopyToCache(nil) error: %v", err)
	}
	if err := update.PutIsHidden(true); err != nil {
		t.Fatalf("PutIsHidden error: %v", err)
	}
	if !update.IsHidden || m.put("IsHidden") != true {
		t.Fatalf("IsHidden field/put = %v/%v", update.IsHidden, m.put("IsHidden"))
	}
}

func TestIStringCollection_MockLifecycle(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	copyMock := f.add(map[string]interface{}{"Count": int32(1), "ReadOnly": true})
	coll := f.add(map[string]interface{}{
		"Count":    int32(2),
		"ReadOnly": false,
		"Item":     nil,
		"Add":      int32(2),
		"Clear":    nil,
		"Insert":   nil,
		"RemoveAt": nil,
		"Copy":     copyMock,
	})
	coll.state.items = []interface{}{"first", "second"}

	sc, err := toIStringCollection(coll.dispatch())
	if err != nil {
		t.Fatalf("toIStringCollection error: %v", err)
	}
	if sc.Count != 2 || sc.ReadOnly {
		t.Fatalf("Count/ReadOnly = %d/%v", sc.Count, sc.ReadOnly)
	}
	if v, err := sc.Item(1); err != nil || v != "second" {
		t.Fatalf("Item(1) = %q, err = %v", v, err)
	}
	values, err := sc.ToSlice()
	if err != nil || len(values) != 2 || values[0] != "first" {
		t.Fatalf("ToSlice = %v, err = %v", values, err)
	}
	if index, err := sc.Add("third"); err != nil || index != 2 || sc.Count != 3 {
		t.Fatalf("Add = %d, err = %v, Count = %d", index, err, sc.Count)
	}
	if err := sc.Insert(0, "zeroth"); err != nil || sc.Count != 4 {
		t.Fatalf("Insert err = %v, Count = %d", err, sc.Count)
	}
	if err := sc.RemoveAt(0); err != nil || sc.Count != 3 {
		t.Fatalf("RemoveAt err = %v, Count = %d", err, sc.Count)
	}
	if err := sc.PutItem(1, "replaced"); err != nil {
		t.Fatalf("PutItem error: %v", err)
	}
	args := coll.putArgs("Item")
	if len(args) != 2 || args[0] != int32(1) || args[1] != "replaced" {
		t.Fatalf("PutItem args = %v", args)
	}
	copied, err := sc.Copy()
	if err != nil || copied == nil || copied.Count != 1 || !copied.ReadOnly {
		t.Fatalf("Copy = %+v, err = %v", copied, err)
	}
	if err := sc.Clear(); err != nil || sc.Count != 0 {
		t.Fatalf("Clear err = %v, Count = %d", err, sc.Count)
	}
}

func TestIUpdateCollection_MockLifecycle(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	updateMock := f.add(f.updateProps())
	copyMock := f.add(map[string]interface{}{"Count": int32(1), "ReadOnly": true})
	coll := f.add(map[string]interface{}{
		"Count":    int32(1),
		"ReadOnly": false,
		"Item":     nil,
		"Add":      int32(1),
		"Clear":    nil,
		"Insert":   nil,
		"RemoveAt": nil,
		"Copy":     copyMock,
	})
	coll.state.items = []interface{}{updateMock}

	uc, err := toIUpdateCollection2(coll.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateCollection2 error: %v", err)
	}
	if uc.Count != 1 || uc.ReadOnly {
		t.Fatalf("Count/ReadOnly = %d/%v", uc.Count, uc.ReadOnly)
	}
	item, err := uc.Item(0)
	if err != nil || item == nil || item.Title != "Test Update" {
		t.Fatalf("Item(0) = %+v, err = %v", item, err)
	}
	slice, err := uc.ToSlice()
	if err != nil || len(slice) != 1 || slice[0].Title != "Test Update" {
		t.Fatalf("ToSlice err = %v, len = %d", err, len(slice))
	}
	if index, err := uc.Add(item); err != nil || index != 1 || uc.Count != 2 {
		t.Fatalf("Add = %d, err = %v, Count = %d", index, err, uc.Count)
	}
	if err := uc.Insert(0, item); err != nil || uc.Count != 3 {
		t.Fatalf("Insert err = %v, Count = %d", err, uc.Count)
	}
	if err := uc.PutItem(0, item); err != nil {
		t.Fatalf("PutItem error: %v", err)
	}
	args := coll.putArgs("Item")
	if len(args) != 2 || args[0] != int32(0) {
		t.Fatalf("PutItem args = %v", args)
	}
	if _, ok := args[1].(uintptr); !ok {
		t.Fatalf("PutItem value should be a dispatch pointer, got %T", args[1])
	}
	copied, err := uc.Copy()
	if err != nil || copied == nil || copied.Count != 1 || !copied.ReadOnly {
		t.Fatalf("Copy = %+v, err = %v", copied, err)
	}
	if err := uc.RemoveAt(0); err != nil || uc.Count != 2 {
		t.Fatalf("RemoveAt err = %v, Count = %d", err, uc.Count)
	}
	if err := uc.Clear(); err != nil || uc.Count != 0 {
		t.Fatalf("Clear err = %v, Count = %d", err, uc.Count)
	}
	if uc.GetDispatch() == nil {
		t.Fatal("GetDispatch returned nil")
	}
}

// --- Batch B fixtures: searcher / session / jobs / results ---

func (f *mockFixture) proxy() *mockDispatch {
	return f.add(map[string]interface{}{
		"Address":            "proxy.example:8080",
		"AutoDetect":         true,
		"BypassList":         f.stringColl("localhost", "*.internal"),
		"BypassProxyOnLocal": true,
		"ReadOnly":           false,
		"UserName":           "proxy-user",
	})
}

func (f *mockFixture) historyEntryProps() map[string]interface{} {
	return map[string]interface{}{
		"ClientApplicationID": "client",
		"Date":                time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
		"Description":         "history description",
		"HResult":             int32(0),
		"Operation":           int32(1),
		"ResultCode":          int32(2),
		"ServerSelection":     int32(1),
		"ServiceID":           "",
		"SupportUrl":          "http://example/support",
		"Title":               "History Title",
		"UninstallationNotes": "notes",
		"UninstallationSteps": f.stringColl("step one"),
		"UnmappedResultCode":  int32(0),
		"UpdateIdentity":      f.identity(),
		"Categories":          f.addItems([]interface{}{f.category()}),
	}
}

func (f *mockFixture) historyEntry() *mockDispatch {
	return f.add(f.historyEntryProps())
}

func (f *mockFixture) exception() *mockDispatch {
	return f.add(map[string]interface{}{
		"Context": int32(1),
		"HResult": int32(-2147024891),
		"Message": "warning message",
	})
}

func (f *mockFixture) searchResult() *mockDispatch {
	return f.add(map[string]interface{}{
		"ResultCode":     int32(2),
		"RootCategories": f.addItems([]interface{}{f.category()}),
		"Updates":        f.addItems([]interface{}{f.add(f.updateProps())}),
		"Warnings":       f.addItems([]interface{}{f.exception()}),
	})
}

func (f *mockFixture) searcherProps() map[string]interface{} {
	return map[string]interface{}{
		"CanAutomaticallyUpgradeService":      true,
		"ClientApplicationID":                 "client",
		"IncludePotentiallySupersededUpdates": true,
		"Online":                              true,
		"ServerSelection":                     int32(1),
		"ServiceID":                           "service-id",
		"IgnoreDownloadPriority":              true,
		"SearchScope":                         SearchScopeMachineAndCurrentUser,
	}
}

func (f *mockFixture) sessionProps() map[string]interface{} {
	return map[string]interface{}{
		"ClientApplicationID": "client",
		"ReadOnly":            false,
		"WebProxy":            f.proxy(),
		"UserLocale":          int32(2052),
	}
}

func (f *mockFixture) downloadResultMock() *mockDispatch {
	return f.add(map[string]interface{}{
		"HResult":    int32(0),
		"ResultCode": int32(2),
	})
}

func (f *mockFixture) installationResultMock() *mockDispatch {
	return f.add(map[string]interface{}{
		"HResult":        int32(0),
		"RebootRequired": true,
		"ResultCode":     int32(2),
	})
}

func TestToIUpdateSearcher_MockFull(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	searcherMock := f.add(f.searcherProps())

	searcher, err := toIUpdateSearcher(searcherMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateSearcher error: %v", err)
	}
	if !searcher.CanAutomaticallyUpgradeService || searcher.ClientApplicationID != "client" ||
		!searcher.IncludePotentiallySupersededUpdates || !searcher.Online ||
		searcher.ServerSelection != 1 || searcher.ServiceID != "service-id" {
		t.Fatalf("core fields = %+v", searcher)
	}
	if !searcher.IgnoreDownloadPriority || searcher.SearchScope != SearchScopeMachineAndCurrentUser {
		t.Fatalf("searcher2/3 fields = %+v", searcher)
	}
}

func TestToIUpdateSearcher_MockOptionalPropertiesAbsent(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	props := f.searcherProps()
	delete(props, "IgnoreDownloadPriority")
	delete(props, "SearchScope")
	searcherMock := f.add(props)

	searcher, err := toIUpdateSearcher(searcherMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateSearcher should tolerate absent optional properties: %v", err)
	}
	if searcher.IgnoreDownloadPriority || searcher.SearchScope != 0 {
		t.Fatalf("optional fields should stay zero-valued: %+v", searcher)
	}
}

func TestIUpdateSearcher_MockMethods(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	resultMock := f.searchResult()
	entriesMock := f.addItems([]interface{}{f.historyEntry()})
	jobMock := f.add(map[string]interface{}{"IsCompleted": false, "AsyncState": int32(42)})
	props := f.searcherProps()
	props["Search"] = resultMock
	props["QueryHistory"] = entriesMock
	props["GetTotalHistoryCount"] = int32(1)
	props["BeginSearch"] = jobMock
	props["EndSearch"] = resultMock
	props["EscapeString"] = "a''b"
	searcherMock := f.add(props)

	searcher, err := toIUpdateSearcher(searcherMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateSearcher error: %v", err)
	}

	result, err := searcher.Search("IsInstalled=0")
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if result.ResultCode != 2 || len(result.Updates) != 1 || result.Updates[0].Title != "Test Update" {
		t.Fatalf("Search result = %+v", result)
	}
	if len(result.RootCategories) != 1 || result.RootCategories[0].Name != "Test Category" {
		t.Fatalf("RootCategories = %+v", result.RootCategories)
	}
	if len(result.Warnings) != 1 || result.Warnings[0].HResult != -2147024891 || result.Warnings[0].Message != "warning message" {
		t.Fatalf("Warnings = %+v", result.Warnings)
	}
	if calls := searcherMock.methodCalls("Search"); len(calls) != 1 || calls[0].Args[0] != "IsInstalled=0" {
		t.Fatalf("Search args = %+v", calls)
	}

	entries, err := searcher.QueryHistory(0, 1)
	if err != nil {
		t.Fatalf("QueryHistory error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("QueryHistory entries = %d", len(entries))
	}
	entry := entries[0]
	if entry.Title != "History Title" || entry.HResult != 0 || entry.ResultCode != 2 || entry.Operation != 1 {
		t.Fatalf("history entry = %+v", entry)
	}
	if entry.Date == nil || !entry.Date.Equal(time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Fatalf("history Date = %v", entry.Date)
	}
	if len(entry.UninstallationSteps) != 1 || entry.UninstallationSteps[0] != "step one" {
		t.Fatalf("UninstallationSteps = %v", entry.UninstallationSteps)
	}
	if entry.UpdateIdentity == nil || entry.UpdateIdentity.RevisionNumber != 100 {
		t.Fatalf("UpdateIdentity = %+v", entry.UpdateIdentity)
	}

	count, err := searcher.GetTotalHistoryCount()
	if err != nil || count != 1 {
		t.Fatalf("GetTotalHistoryCount = %d, err = %v", count, err)
	}
	if _, err := searcher.QueryHistoryAll(); err != nil {
		t.Fatalf("QueryHistoryAll error: %v", err)
	}
	historyCalls := searcherMock.methodCalls("QueryHistory")
	if len(historyCalls) != 2 || historyCalls[1].Args[0] != int32(0) || historyCalls[1].Args[1] != int32(1) {
		t.Fatalf("QueryHistoryAll should call QueryHistory(0, count): %+v", historyCalls)
	}

	job, err := searcher.BeginSearch("IsInstalled=0")
	if err != nil {
		t.Fatalf("BeginSearch error: %v", err)
	}
	if job == nil || job.IsCompleted {
		t.Fatalf("BeginSearch job = %+v", job)
	}
	beginCalls := searcherMock.methodCalls("BeginSearch")
	if len(beginCalls) != 1 || len(beginCalls[0].Args) != 3 || beginCalls[0].Args[0] != "IsInstalled=0" || beginCalls[0].Args[2] != nil {
		t.Fatalf("BeginSearch args = %+v", beginCalls)
	}
	if _, ok := beginCalls[0].Args[1].(uintptr); !ok {
		t.Fatalf("BeginSearch callback should be a dispatch pointer, got %T", beginCalls[0].Args[1])
	}

	if _, err := searcher.BeginSearchWithState("Type='Software'", int32(42)); err != nil {
		t.Fatalf("BeginSearchWithState error: %v", err)
	}
	beginCalls = searcherMock.methodCalls("BeginSearch")
	if len(beginCalls) != 2 || beginCalls[1].Args[2] != int32(42) {
		t.Fatalf("BeginSearchWithState state arg = %+v", beginCalls)
	}
	state, err := job.GetAsyncState()
	if err != nil || state != int32(42) {
		t.Fatalf("job GetAsyncState = %v, err = %v", state, err)
	}

	endResult, err := searcher.EndSearch(job)
	if err != nil || endResult.ResultCode != 2 {
		t.Fatalf("EndSearch = %+v, err = %v", endResult, err)
	}

	escaped, err := searcher.EscapeString("a'b")
	if err != nil || escaped != "a''b" {
		t.Fatalf("EscapeString = %q, err = %v", escaped, err)
	}
	if calls := searcherMock.methodCalls("EscapeString"); len(calls) != 1 || calls[0].Args[0] != "a'b" {
		t.Fatalf("EscapeString args = %+v", calls)
	}
}

func TestIUpdateSearcher_MockSetters(t *testing.T) {
	// Register the property names so GetIDsOfNames resolves them for
	// PROPERTYPUT; values are irrelevant for put-only usage.
	m := newMockDispatch(map[string]interface{}{
		"ClientApplicationID":                 nil,
		"ServerSelection":                     nil,
		"ServiceID":                           nil,
		"Online":                              nil,
		"IncludePotentiallySupersededUpdates": nil,
		"CanAutomaticallyUpgradeService":      nil,
		"IgnoreDownloadPriority":              nil,
		"SearchScope":                         nil,
	})
	defer m.cleanup()
	searcher := &IUpdateSearcher{disp: m.dispatch()}

	setters := []struct {
		name string
		call func() error
		want interface{}
	}{
		{"ClientApplicationID", func() error { return searcher.PutClientApplicationID("app") }, "app"},
		{"ServerSelection", func() error { return searcher.PutServerSelection(2) }, int32(2)},
		{"ServiceID", func() error { return searcher.PutServiceID("svc") }, "svc"},
		{"Online", func() error { return searcher.PutOnline(false) }, false},
		{"IncludePotentiallySupersededUpdates", func() error { return searcher.PutIncludePotentiallySupersededUpdates(true) }, true},
		{"CanAutomaticallyUpgradeService", func() error { return searcher.PutCanAutomaticallyUpgradeService(false) }, false},
		{"IgnoreDownloadPriority", func() error { return searcher.PutIgnoreDownloadPriority(true) }, true},
		{"SearchScope", func() error { return searcher.PutSearchScope(SearchScopeAllUsers) }, SearchScopeAllUsers},
	}
	for _, s := range setters {
		if err := s.call(); err != nil {
			t.Fatalf("Put%s error: %v", s.name, err)
		}
		if got := m.put(s.name); got != s.want {
			t.Fatalf("Put%s recorded %v, want %v", s.name, got, s.want)
		}
	}
	if searcher.ClientApplicationID != "app" || searcher.ServerSelection != 2 || searcher.ServiceID != "svc" ||
		searcher.Online || !searcher.IncludePotentiallySupersededUpdates || searcher.CanAutomaticallyUpgradeService ||
		!searcher.IgnoreDownloadPriority || searcher.SearchScope != SearchScopeAllUsers {
		t.Fatalf("setter fields not updated: %+v", searcher)
	}
}

func TestToIUpdateSession_MockFull(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	sessionMock := f.add(f.sessionProps())

	session, err := toIUpdateSession(sessionMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateSession error: %v", err)
	}
	if session.ClientApplicationID != "client" || session.ReadOnly || session.UserLocale != 2052 {
		t.Fatalf("session fields = %+v", session)
	}
	proxy := session.WebProxy
	if proxy == nil || proxy.Address != "proxy.example:8080" || !proxy.AutoDetect ||
		!proxy.BypassProxyOnLocal || proxy.ReadOnly || proxy.UserName != "proxy-user" {
		t.Fatalf("WebProxy = %+v", proxy)
	}
	if len(proxy.BypassList) != 2 || proxy.BypassList[0] != "localhost" || proxy.BypassList[1] != "*.internal" {
		t.Fatalf("BypassList = %v", proxy.BypassList)
	}
}

func TestToIUpdateSession_MockOptionalPropertiesAbsent(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	props := f.sessionProps()
	delete(props, "UserLocale")
	sessionMock := f.add(props)

	session, err := toIUpdateSession(sessionMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateSession should tolerate absent UserLocale: %v", err)
	}
	if session.UserLocale != 0 {
		t.Fatalf("UserLocale should stay zero-valued: %d", session.UserLocale)
	}
}

func TestIUpdateSession_MockMethods(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	updateColl := f.addItems([]interface{}{f.add(f.updateProps())})
	downloaderMock := f.add(map[string]interface{}{
		"ClientApplicationID": "downloader",
		"IsForced":            false,
		"Priority":            DownloadPriorityDpNormal,
		"Updates":             updateColl,
	})
	installerMock := f.add(map[string]interface{}{
		"AllowSourcePrompts":               true,
		"ClientApplicationID":              "installer",
		"IsBusy":                           false,
		"IsForced":                         false,
		"ForceQuiet":                       true,
		"RebootRequiredBeforeInstallation": false,
		"Updates":                          updateColl,
	})
	searcherMock := f.add(f.searcherProps())
	managerMock := f.add(map[string]interface{}{
		"Services":            f.addItems(nil),
		"ClientApplicationID": "manager",
	})
	entriesMock := f.addItems([]interface{}{f.historyEntry()})
	props := f.sessionProps()
	props["CreateUpdateDownloader"] = downloaderMock
	props["CreateUpdateInstaller"] = installerMock
	props["CreateUpdateSearcher"] = searcherMock
	props["CreateUpdateServiceManager"] = managerMock
	props["QueryHistory"] = entriesMock
	sessionMock := f.add(props)

	session, err := toIUpdateSession(sessionMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateSession error: %v", err)
	}

	downloader, err := session.CreateUpdateDownloader()
	if err != nil || downloader.ClientApplicationID != "downloader" || downloader.Priority != DownloadPriorityDpNormal ||
		len(downloader.Updates) != 1 || downloader.Updates[0].Title != "Test Update" {
		t.Fatalf("CreateUpdateDownloader = %+v, err = %v", downloader, err)
	}
	installer, err := session.CreateUpdateInstaller()
	if err != nil || installer.ClientApplicationID != "installer" || !installer.AllowSourcePrompts ||
		!installer.ForceQuiet || len(installer.Updates) != 1 {
		t.Fatalf("CreateUpdateInstaller = %+v, err = %v", installer, err)
	}
	searcher, err := session.CreateUpdateSearcher()
	if err != nil || searcher.ServiceID != "service-id" {
		t.Fatalf("CreateUpdateSearcher = %+v, err = %v", searcher, err)
	}
	manager, err := session.CreateUpdateServiceManager()
	if err != nil || manager.ClientApplicationID != "manager" || len(manager.Services) != 0 {
		t.Fatalf("CreateUpdateServiceManager = %+v, err = %v", manager, err)
	}
	entries, err := session.QueryHistory("ServiceID='' and IsInstalled=1", 0, 1)
	if err != nil || len(entries) != 1 || entries[0].Title != "History Title" {
		t.Fatalf("QueryHistory = %+v, err = %v", entries, err)
	}
	if calls := sessionMock.methodCalls("QueryHistory"); len(calls) != 1 || len(calls[0].Args) != 3 ||
		calls[0].Args[0] != "ServiceID='' and IsInstalled=1" || calls[0].Args[1] != int32(0) || calls[0].Args[2] != int32(1) {
		t.Fatalf("QueryHistory args = %+v", calls)
	}

	if err := session.PutClientApplicationID("new-app"); err != nil || session.ClientApplicationID != "new-app" || sessionMock.put("ClientApplicationID") != "new-app" {
		t.Fatalf("PutClientApplicationID err = %v, field = %q", err, session.ClientApplicationID)
	}
	newProxy, err := toIWebProxy(f.proxy().dispatch())
	if err != nil {
		t.Fatalf("toIWebProxy error: %v", err)
	}
	if err := session.PutWebProxy(newProxy); err != nil || session.WebProxy != newProxy {
		t.Fatalf("PutWebProxy err = %v", err)
	}
	if _, ok := sessionMock.put("WebProxy").(uintptr); !ok {
		t.Fatalf("PutWebProxy should record a dispatch pointer, got %T", sessionMock.put("WebProxy"))
	}
	if err := session.PutWebProxy(nil); err != nil || session.WebProxy != nil {
		t.Fatalf("PutWebProxy(nil) err = %v, field = %+v", err, session.WebProxy)
	}
	if err := session.PutUserLocale(1033); err != nil || session.UserLocale != 1033 || sessionMock.put("UserLocale") != int32(1033) {
		t.Fatalf("PutUserLocale err = %v, field = %d", err, session.UserLocale)
	}
}

func TestJobs_MockLifecycle(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()

	searchJobMock := f.add(map[string]interface{}{
		"IsCompleted":  true,
		"AsyncState":   int32(42),
		"CleanUp":      nil,
		"RequestAbort": nil,
	})
	searchJob, err := toISearchJob(searchJobMock.dispatch())
	if err != nil || !searchJob.IsCompleted {
		t.Fatalf("toISearchJob = %+v, err = %v", searchJob, err)
	}
	if completed, err := searchJob.GetIsCompleted(); err != nil || !completed {
		t.Fatalf("GetIsCompleted = %v, err = %v", completed, err)
	}
	if state, err := searchJob.GetAsyncState(); err != nil || state != int32(42) {
		t.Fatalf("GetAsyncState = %v, err = %v", state, err)
	}
	if err := searchJob.RequestAbort(); err != nil {
		t.Fatalf("RequestAbort error: %v", err)
	}
	if err := searchJob.CleanUp(); err != nil {
		t.Fatalf("CleanUp error: %v", err)
	}

	updateColl := f.addItems([]interface{}{f.add(f.updateProps())})
	downloadProgressMock := f.add(map[string]interface{}{
		"CurrentUpdateBytesDownloaded": int64(100),
		"CurrentUpdateBytesToDownload": int64(200),
		"CurrentUpdateDownloadPhase":   int32(2),
		"CurrentUpdateIndex":           int32(0),
		"CurrentUpdatePercentComplete": int32(50),
		"PercentComplete":              int32(25),
		"TotalBytesDownloaded":         int64(100),
		"TotalBytesToDownload":         int64(400),
		"GetUpdateResult":              f.downloadResultMock(),
	})
	downloadJobMock := f.add(map[string]interface{}{
		"IsCompleted":  false,
		"AsyncState":   nil,
		"Updates":      updateColl,
		"GetProgress":  downloadProgressMock,
		"CleanUp":      nil,
		"RequestAbort": nil,
	})
	downloadJob, err := toIDownloadJob(downloadJobMock.dispatch())
	if err != nil || downloadJob.IsCompleted || len(downloadJob.Updates) != 1 || downloadJob.Updates[0].Title != "Test Update" {
		t.Fatalf("toIDownloadJob = %+v, err = %v", downloadJob, err)
	}
	if state, err := downloadJob.GetAsyncState(); err != nil || state != nil {
		t.Fatalf("GetAsyncState for VT_EMPTY = %v, err = %v", state, err)
	}
	if completed, err := downloadJob.GetIsCompleted(); err != nil || completed {
		t.Fatalf("GetIsCompleted = %v, err = %v", completed, err)
	}
	progress, err := downloadJob.GetProgress()
	if err != nil {
		t.Fatalf("GetProgress error: %v", err)
	}
	if progress.CurrentUpdateBytesDownloaded != 100 || progress.CurrentUpdateBytesToDownload != 200 ||
		progress.CurrentUpdateDownloadPhase != 2 || progress.CurrentUpdateIndex != 0 ||
		progress.CurrentUpdatePercentComplete != 50 || progress.PercentComplete != 25 ||
		progress.TotalBytesDownloaded != 100 || progress.TotalBytesToDownload != 400 {
		t.Fatalf("download progress = %+v", progress)
	}
	updateResult, err := progress.GetUpdateResult(0)
	if err != nil || updateResult.HResult != 0 || updateResult.ResultCode != 2 {
		t.Fatalf("progress GetUpdateResult = %+v, err = %v", updateResult, err)
	}
	if calls := downloadProgressMock.methodCalls("GetUpdateResult"); len(calls) != 1 || calls[0].Args[0] != int32(0) {
		t.Fatalf("GetUpdateResult args = %+v", calls)
	}
	if err := downloadJob.RequestAbort(); err != nil {
		t.Fatalf("download RequestAbort error: %v", err)
	}
	if err := downloadJob.CleanUp(); err != nil {
		t.Fatalf("download CleanUp error: %v", err)
	}

	installProgressMock := f.add(map[string]interface{}{
		"CurrentUpdateIndex":           int32(1),
		"CurrentUpdatePercentComplete": int32(75),
		"PercentComplete":              int32(60),
		"GetUpdateResult":              f.installationResultMock(),
	})
	installJobMock := f.add(map[string]interface{}{
		"IsCompleted":  true,
		"AsyncState":   "state-token",
		"Updates":      updateColl,
		"GetProgress":  installProgressMock,
		"CleanUp":      nil,
		"RequestAbort": nil,
	})
	installJob, err := toIInstallationJob(installJobMock.dispatch())
	if err != nil || !installJob.IsCompleted || len(installJob.Updates) != 1 {
		t.Fatalf("toIInstallationJob = %+v, err = %v", installJob, err)
	}
	if state, err := installJob.GetAsyncState(); err != nil || state != "state-token" {
		t.Fatalf("install GetAsyncState = %v, err = %v", state, err)
	}
	installProgress, err := installJob.GetProgress()
	if err != nil || installProgress.CurrentUpdateIndex != 1 || installProgress.CurrentUpdatePercentComplete != 75 || installProgress.PercentComplete != 60 {
		t.Fatalf("install progress = %+v, err = %v", installProgress, err)
	}
	installUpdateResult, err := installProgress.GetUpdateResult(1)
	if err != nil || installUpdateResult.HResult != 0 || !installUpdateResult.RebootRequired || installUpdateResult.ResultCode != 2 {
		t.Fatalf("install progress GetUpdateResult = %+v, err = %v", installUpdateResult, err)
	}
	if err := installJob.RequestAbort(); err != nil {
		t.Fatalf("install RequestAbort error: %v", err)
	}
	if err := installJob.CleanUp(); err != nil {
		t.Fatalf("install CleanUp error: %v", err)
	}
}

func TestResults_MockConversions(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()

	downloadResultMock := f.add(map[string]interface{}{
		"HResult":         int32(0),
		"ResultCode":      int32(2),
		"GetUpdateResult": f.downloadResultMock(),
	})
	downloadResult, err := toIDownloadResult(downloadResultMock.dispatch())
	if err != nil || downloadResult.HResult != 0 || downloadResult.ResultCode != 2 {
		t.Fatalf("toIDownloadResult = %+v, err = %v", downloadResult, err)
	}
	updateDownloadResult, err := downloadResult.GetUpdateResult(0)
	if err != nil || updateDownloadResult.HResult != 0 || updateDownloadResult.ResultCode != 2 {
		t.Fatalf("download GetUpdateResult = %+v, err = %v", updateDownloadResult, err)
	}

	installationResultMock := f.add(map[string]interface{}{
		"HResult":         int32(0),
		"RebootRequired":  true,
		"ResultCode":      int32(2),
		"GetUpdateResult": f.installationResultMock(),
	})
	installationResult, err := toIInstallationResult(installationResultMock.dispatch())
	if err != nil || installationResult.HResult != 0 || !installationResult.RebootRequired || installationResult.ResultCode != 2 {
		t.Fatalf("toIInstallationResult = %+v, err = %v", installationResult, err)
	}
	updateInstallResult, err := installationResult.GetUpdateResult(0)
	if err != nil || updateInstallResult.HResult != 0 || !updateInstallResult.RebootRequired || updateInstallResult.ResultCode != 2 {
		t.Fatalf("installation GetUpdateResult = %+v, err = %v", updateInstallResult, err)
	}
	if calls := installationResultMock.methodCalls("GetUpdateResult"); len(calls) != 1 || calls[0].Args[0] != int32(0) {
		t.Fatalf("GetUpdateResult args = %+v", calls)
	}
}

// --- Batch C fixtures/tests: installer / downloader ---

func (f *mockFixture) installerProps() map[string]interface{} {
	return map[string]interface{}{
		"AllowSourcePrompts":               true,
		"ClientApplicationID":              "installer",
		"IsBusy":                           false,
		"IsForced":                         false,
		"ForceQuiet":                       true,
		"ParentHwnd":                       int64(12345),
		"ParentWindow":                     f.add(map[string]interface{}{}).unknown(),
		"RebootRequiredBeforeInstallation": false,
		"Updates":                          f.addItems([]interface{}{f.add(f.updateProps())}),
		"AttemptCloseAppsIfNecessary":      true,
	}
}

func TestToIUpdateInstaller_MockFull(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	installerMock := f.add(f.installerProps())

	installer, err := toIUpdateInstaller(installerMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateInstaller error: %v", err)
	}
	if !installer.AllowSourcePrompts || installer.ClientApplicationID != "installer" || installer.IsBusy ||
		installer.IsForced || !installer.ForceQuiet || installer.RebootRequiredBeforeInstallation {
		t.Fatalf("installer core fields = %+v", installer)
	}
	if installer.ParentHwnd != 12345 || installer.ParentWindow == nil {
		t.Fatalf("ParentHwnd/ParentWindow = %d/%v", installer.ParentHwnd, installer.ParentWindow)
	}
	if !installer.AttemptCloseAppsIfNecessary {
		t.Fatal("AttemptCloseAppsIfNecessary not populated")
	}
	if len(installer.Updates) != 1 || installer.Updates[0].Title != "Test Update" {
		t.Fatalf("Updates = %+v", installer.Updates)
	}
}

func TestToIUpdateInstaller_MockOptionalPropertiesAbsent(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	props := f.installerProps()
	delete(props, "ParentHwnd")
	delete(props, "ParentWindow")
	delete(props, "AttemptCloseAppsIfNecessary")
	installerMock := f.add(props)

	installer, err := toIUpdateInstaller(installerMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateInstaller should tolerate absent optional properties: %v", err)
	}
	if installer.ParentHwnd != 0 || installer.ParentWindow != nil || installer.AttemptCloseAppsIfNecessary {
		t.Fatalf("optional fields should stay zero-valued: %+v", installer)
	}
}

func TestIUpdateInstaller_MockMethods(t *testing.T) {
	// Install/Uninstall/PutUpdates build a real Microsoft.Update.UpdateColl
	// via COM, so COM must be initialized on this (locked) OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole.CoInitialize(0)
	defer ole.CoUninitialize()
	f := &mockFixture{}
	defer f.cleanup()
	resultMock := f.installationResultMock()
	jobMock := f.add(map[string]interface{}{
		"IsCompleted": false,
		"AsyncState":  nil,
		"Updates":     f.addItems(nil),
	})
	props := f.installerProps()
	props["Install"] = resultMock
	props["Uninstall"] = resultMock
	props["BeginInstall"] = jobMock
	props["BeginUninstall"] = jobMock
	props["EndInstall"] = resultMock
	props["EndUninstall"] = resultMock
	props["RunWizard"] = resultMock
	props["Commit"] = nil
	installerMock := f.add(props)

	installer, err := toIUpdateInstaller(installerMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateInstaller error: %v", err)
	}

	// Passing nil updates builds a real empty Microsoft.Update.UpdateColl,
	// which works on Windows CI without a live agent or admin rights.
	installResult, err := installer.Install(nil)
	if err != nil || installResult.ResultCode != 2 || !installResult.RebootRequired {
		t.Fatalf("Install = %+v, err = %v", installResult, err)
	}
	uninstallResult, err := installer.Uninstall(nil)
	if err != nil || uninstallResult.ResultCode != 2 {
		t.Fatalf("Uninstall = %+v, err = %v", uninstallResult, err)
	}
	job, err := installer.BeginInstall(nil)
	if err != nil || job == nil || job.IsCompleted {
		t.Fatalf("BeginInstall = %+v, err = %v", job, err)
	}
	beginCalls := installerMock.methodCalls("BeginInstall")
	if len(beginCalls) != 1 || len(beginCalls[0].Args) != 3 || beginCalls[0].Args[2] != nil {
		t.Fatalf("BeginInstall args = %+v", beginCalls)
	}
	if _, err := installer.BeginInstallWithState(nil, int32(7)); err != nil {
		t.Fatalf("BeginInstallWithState error: %v", err)
	}
	beginCalls = installerMock.methodCalls("BeginInstall")
	if len(beginCalls) != 2 || beginCalls[1].Args[2] != int32(7) {
		t.Fatalf("BeginInstallWithState state arg = %+v", beginCalls)
	}
	if _, err := installer.BeginUninstall(nil); err != nil {
		t.Fatalf("BeginUninstall error: %v", err)
	}
	if _, err := installer.BeginUninstallWithState(nil, "token"); err != nil {
		t.Fatalf("BeginUninstallWithState error: %v", err)
	}
	uninstallCalls := installerMock.methodCalls("BeginUninstall")
	if len(uninstallCalls) != 2 || uninstallCalls[1].Args[2] != "token" {
		t.Fatalf("BeginUninstallWithState state arg = %+v", uninstallCalls)
	}
	if endResult, err := installer.EndInstall(job); err != nil || endResult.ResultCode != 2 {
		t.Fatalf("EndInstall = %+v, err = %v", endResult, err)
	}
	if endResult, err := installer.EndUninstall(job); err != nil || endResult.ResultCode != 2 {
		t.Fatalf("EndUninstall = %+v, err = %v", endResult, err)
	}
	wizardResult, err := installer.RunWizard("Setup")
	if err != nil || wizardResult.ResultCode != 2 {
		t.Fatalf("RunWizard = %+v, err = %v", wizardResult, err)
	}
	if calls := installerMock.methodCalls("RunWizard"); len(calls) != 1 || calls[0].Args[0] != "Setup" {
		t.Fatalf("RunWizard args = %+v", calls)
	}
	if err := installer.Commit(0); err != nil {
		t.Fatalf("Commit error: %v", err)
	}
	if calls := installerMock.methodCalls("Commit"); len(calls) != 1 || calls[0].Args[0] != int32(0) {
		t.Fatalf("Commit args = %+v", calls)
	}

	if err := installer.PutUpdates(nil); err != nil {
		t.Fatalf("PutUpdates error: %v", err)
	}
	if installer.Updates != nil {
		t.Fatalf("PutUpdates should sync the Updates field, got %+v", installer.Updates)
	}
	if _, ok := installerMock.put("Updates").(uintptr); !ok {
		t.Fatalf("PutUpdates should record a dispatch pointer, got %T", installerMock.put("Updates"))
	}
	if err := installer.PutParentHwnd(0x4242); err != nil || installer.ParentHwnd != 0x4242 || installerMock.put("ParentHwnd") != uint64(0x4242) {
		t.Fatalf("PutParentHwnd err = %v, field = %d, put = %v", err, installer.ParentHwnd, installerMock.put("ParentHwnd"))
	}
	window := f.add(map[string]interface{}{}).unknown()
	if err := installer.PutParentWindow(window); err != nil || installer.ParentWindow != window {
		t.Fatalf("PutParentWindow err = %v", err)
	}
	if _, ok := installerMock.put("ParentWindow").(uintptr); !ok {
		t.Fatalf("PutParentWindow should record a dispatch pointer, got %T", installerMock.put("ParentWindow"))
	}
	if err := installer.PutParentWindow(nil); err != nil || installer.ParentWindow != nil {
		t.Fatalf("PutParentWindow(nil) err = %v, field = %v", err, installer.ParentWindow)
	}
	if err := installer.PutAttemptCloseAppsIfNecessary(false); err != nil || installer.AttemptCloseAppsIfNecessary || installerMock.put("AttemptCloseAppsIfNecessary") != false {
		t.Fatalf("PutAttemptCloseAppsIfNecessary err = %v", err)
	}
	if err := installer.PutForceQuiet(false); err != nil || installer.ForceQuiet {
		t.Fatalf("PutForceQuiet err = %v", err)
	}
	if err := installer.PutIsForced(true); err != nil || !installer.IsForced {
		t.Fatalf("PutIsForced err = %v", err)
	}
	if err := installer.PutAllowSourcePrompts(false); err != nil || installer.AllowSourcePrompts {
		t.Fatalf("PutAllowSourcePrompts err = %v", err)
	}
	if err := installer.PutClientApplicationID("new-installer"); err != nil || installer.ClientApplicationID != "new-installer" {
		t.Fatalf("PutClientApplicationID err = %v", err)
	}
}

func TestIUpdateDownloader_MockMethods(t *testing.T) {
	// Download/PutUpdates build a real Microsoft.Update.UpdateColl via COM.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole.CoInitialize(0)
	defer ole.CoUninitialize()
	f := &mockFixture{}
	defer f.cleanup()
	resultMock := f.downloadResultMock()
	jobMock := f.add(map[string]interface{}{
		"IsCompleted": false,
		"AsyncState":  nil,
		"Updates":     f.addItems(nil),
	})
	downloaderMock := f.add(map[string]interface{}{
		"ClientApplicationID": "downloader",
		"IsForced":            false,
		"Priority":            DownloadPriorityDpNormal,
		"Updates":             f.addItems(nil),
		"Download":            resultMock,
		"Download2":           resultMock,
		"BeginDownload":       jobMock,
		"BeginDownload2":      jobMock,
		"EndDownload":         resultMock,
	})

	downloader, err := toIUpdateDownloader(downloaderMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateDownloader error: %v", err)
	}
	if downloader.ClientApplicationID != "downloader" || downloader.Priority != DownloadPriorityDpNormal {
		t.Fatalf("downloader fields = %+v", downloader)
	}

	downloadResult, err := downloader.Download(nil)
	if err != nil || downloadResult.ResultCode != 2 {
		t.Fatalf("Download = %+v, err = %v", downloadResult, err)
	}
	download2Result, err := downloader.Download2(nil, DownloadTypeUpdateBootstrapper)
	if err != nil || download2Result.ResultCode != 2 {
		t.Fatalf("Download2 = %+v, err = %v", download2Result, err)
	}
	if calls := downloaderMock.methodCalls("Download2"); len(calls) != 1 || calls[0].Args[0] != DownloadTypeUpdateBootstrapper {
		t.Fatalf("Download2 args = %+v", calls)
	}
	job, err := downloader.BeginDownload(nil)
	if err != nil || job == nil {
		t.Fatalf("BeginDownload = %+v, err = %v", job, err)
	}
	if _, err := downloader.BeginDownloadWithState(nil, int32(9)); err != nil {
		t.Fatalf("BeginDownloadWithState error: %v", err)
	}
	beginCalls := downloaderMock.methodCalls("BeginDownload")
	if len(beginCalls) != 2 || beginCalls[0].Args[2] != nil || beginCalls[1].Args[2] != int32(9) {
		t.Fatalf("BeginDownload state args = %+v", beginCalls)
	}
	if _, err := downloader.BeginDownload2(nil, DownloadTypeFull); err != nil {
		t.Fatalf("BeginDownload2 error: %v", err)
	}
	begin2Calls := downloaderMock.methodCalls("BeginDownload2")
	if len(begin2Calls) != 1 || len(begin2Calls[0].Args) != 4 || begin2Calls[0].Args[0] != DownloadTypeFull {
		t.Fatalf("BeginDownload2 args = %+v", begin2Calls)
	}
	if endResult, err := downloader.EndDownload(job); err != nil || endResult.ResultCode != 2 {
		t.Fatalf("EndDownload = %+v, err = %v", endResult, err)
	}

	if err := downloader.PutUpdates(nil); err != nil || downloader.Updates != nil {
		t.Fatalf("PutUpdates err = %v", err)
	}
	if _, ok := downloaderMock.put("Updates").(uintptr); !ok {
		t.Fatalf("PutUpdates should record a dispatch pointer, got %T", downloaderMock.put("Updates"))
	}
	if err := downloader.PutClientApplicationID("new-downloader"); err != nil || downloader.ClientApplicationID != "new-downloader" {
		t.Fatalf("PutClientApplicationID err = %v", err)
	}
	if err := downloader.PutIsForced(true); err != nil || !downloader.IsForced {
		t.Fatalf("PutIsForced err = %v", err)
	}
	if err := downloader.PutPriority(DownloadPriorityDpHigh); err != nil || downloader.Priority != DownloadPriorityDpHigh {
		t.Fatalf("PutPriority err = %v", err)
	}
}

// --- Batch D fixtures/tests: AU settings / service manager / registration /
// service cert / history categories / delta-compressed content ---

func (f *mockFixture) auSettingsProps() map[string]interface{} {
	return map[string]interface{}{
		"NotificationLevel":         int32(4),
		"ReadOnly":                  false,
		"Required":                  false,
		"ScheduledInstallationDay":  int32(0),
		"ScheduledInstallationTime": int32(3),
		"IncludeRecommendedUpdates": true,
		"NonAdministratorsElevated": true,
		"FeaturedUpdatesEnabled":    true,
	}
}

func (f *mockFixture) serviceProps() map[string]interface{} {
	return map[string]interface{}{
		"CanRegisterWithAU":     true,
		"IsManaged":             false,
		"IsRegisteredWithAU":    true,
		"IsScanPackageService":  false,
		"IssueDate":             time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		"ExpirationDate":        time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
		"Name":                  "Microsoft Update",
		"OffersWindowsUpdates":  true,
		"RedirectUrls":          f.stringColl("https://example/redirect"),
		"ServiceID":             "7971f918-a847-4430-9279-4a52d1fe1167",
		"ServiceUrl":            "https://example/update",
		"SetupPrefix":           "",
		"ContentValidationCert": []byte{0x30, 0x82, 0x01, 0x0a},
		"IsDefaultAUService":    true,
	}
}

func TestIAutomaticUpdatesSettings_MockFull(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	settingsMock := f.add(f.auSettingsProps())

	settings, err := toIAutomaticUpdatesSettings(settingsMock.dispatch())
	if err != nil {
		t.Fatalf("toIAutomaticUpdatesSettings error: %v", err)
	}
	if settings.NotificationLevel != 4 || settings.ReadOnly || settings.Required ||
		settings.ScheduledInstallationDay != 0 || settings.ScheduledInstallationTime != 3 {
		t.Fatalf("settings core fields = %+v", settings)
	}
	if !settings.IncludeRecommendedUpdates || !settings.NonAdministratorsElevated || !settings.FeaturedUpdatesEnabled {
		t.Fatalf("settings2/3 fields = %+v", settings)
	}
}

func TestIAutomaticUpdatesSettings_MockOptionalPropertiesAbsent(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	props := f.auSettingsProps()
	delete(props, "IncludeRecommendedUpdates")
	delete(props, "NonAdministratorsElevated")
	delete(props, "FeaturedUpdatesEnabled")
	settingsMock := f.add(props)

	settings, err := toIAutomaticUpdatesSettings(settingsMock.dispatch())
	if err != nil {
		t.Fatalf("toIAutomaticUpdatesSettings should tolerate absent optional properties: %v", err)
	}
	if settings.IncludeRecommendedUpdates || settings.NonAdministratorsElevated || settings.FeaturedUpdatesEnabled {
		t.Fatalf("optional fields should stay zero-valued: %+v", settings)
	}
}

func TestIAutomaticUpdatesSettings_MockMethods(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	props := f.auSettingsProps()
	props["Refresh"] = nil
	props["Save"] = nil
	props["CheckPermission"] = true
	settingsMock := f.add(props)

	settings, err := toIAutomaticUpdatesSettings(settingsMock.dispatch())
	if err != nil {
		t.Fatalf("toIAutomaticUpdatesSettings error: %v", err)
	}

	hasPermission, err := settings.CheckPermission(AutomaticUpdatesUserTypeAuutLocalAdministrator, AutomaticUpdatesPermissionTypeAuptSetIncludeRecommendedUpdates)
	if err != nil || !hasPermission {
		t.Fatalf("CheckPermission = %v, err = %v", hasPermission, err)
	}
	if calls := settingsMock.methodCalls("CheckPermission"); len(calls) != 1 ||
		calls[0].Args[0] != AutomaticUpdatesUserTypeAuutLocalAdministrator ||
		calls[0].Args[1] != AutomaticUpdatesPermissionTypeAuptSetIncludeRecommendedUpdates {
		t.Fatalf("CheckPermission args = %+v", calls)
	}

	// Refresh must re-read and copy every field, including settings2/3.
	settings.NotificationLevel = 0
	settings.IncludeRecommendedUpdates = false
	settings.NonAdministratorsElevated = false
	settings.FeaturedUpdatesEnabled = false
	if err := settings.Refresh(); err != nil {
		t.Fatalf("Refresh error: %v", err)
	}
	if settings.NotificationLevel != 4 || !settings.IncludeRecommendedUpdates ||
		!settings.NonAdministratorsElevated || !settings.FeaturedUpdatesEnabled {
		t.Fatalf("Refresh did not restore fields: %+v", settings)
	}
	if err := settings.Save(); err != nil {
		t.Fatalf("Save error: %v", err)
	}

	if err := settings.PutNotificationLevel(2); err != nil || settings.NotificationLevel != 2 || settingsMock.put("NotificationLevel") != int32(2) {
		t.Fatalf("PutNotificationLevel err = %v", err)
	}
	if err := settings.PutScheduledInstallationDay(1); err != nil || settings.ScheduledInstallationDay != 1 {
		t.Fatalf("PutScheduledInstallationDay err = %v", err)
	}
	if err := settings.PutScheduledInstallationTime(4); err != nil || settings.ScheduledInstallationTime != 4 {
		t.Fatalf("PutScheduledInstallationTime err = %v", err)
	}
	if err := settings.PutIncludeRecommendedUpdates(false); err != nil || settings.IncludeRecommendedUpdates || settingsMock.put("IncludeRecommendedUpdates") != false {
		t.Fatalf("PutIncludeRecommendedUpdates err = %v", err)
	}
	if err := settings.PutNonAdministratorsElevated(false); err != nil || settings.NonAdministratorsElevated {
		t.Fatalf("PutNonAdministratorsElevated err = %v", err)
	}
	if err := settings.PutFeaturedUpdatesEnabled(false); err != nil || settings.FeaturedUpdatesEnabled {
		t.Fatalf("PutFeaturedUpdatesEnabled err = %v", err)
	}
}

func TestToIUpdateService_MockFull(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	serviceMock := f.add(f.serviceProps())

	service, err := toIUpdateService(serviceMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateService error: %v", err)
	}
	if !service.CanRegisterWithAU || service.IsManaged || !service.IsRegisteredWithAU || service.IsScanPackageService ||
		service.Name != "Microsoft Update" || !service.OffersWindowsUpdates ||
		service.ServiceID != "7971f918-a847-4430-9279-4a52d1fe1167" || service.ServiceUrl != "https://example/update" {
		t.Fatalf("service fields = %+v", service)
	}
	if service.IssueDate == nil || !service.IssueDate.Equal(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)) ||
		service.ExpirationDate == nil || !service.ExpirationDate.Equal(time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("service dates = %v/%v", service.IssueDate, service.ExpirationDate)
	}
	if len(service.RedirectUrls) != 1 || service.RedirectUrls[0] != "https://example/redirect" {
		t.Fatalf("RedirectUrls = %v", service.RedirectUrls)
	}
	if len(service.ContentValidationCert) != 4 || service.ContentValidationCert[0] != 0x30 || service.ContentValidationCert[3] != 0x0a {
		t.Fatalf("ContentValidationCert = %v", service.ContentValidationCert)
	}
	if !service.IsDefaultAUService {
		t.Fatal("IsDefaultAUService not populated")
	}
}

func TestToIUpdateService_MockOptionalPropertiesAbsent(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	props := f.serviceProps()
	delete(props, "ContentValidationCert")
	delete(props, "IsDefaultAUService")
	serviceMock := f.add(props)

	service, err := toIUpdateService(serviceMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateService should tolerate absent optional properties: %v", err)
	}
	if service.ContentValidationCert != nil || service.IsDefaultAUService {
		t.Fatalf("optional fields should stay zero-valued: %+v", service)
	}
}

func TestIUpdateServiceRegistration_MockFull(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	regMock := f.add(map[string]interface{}{
		"IsPendingRegistrationWithAU": false,
		"RegistrationState":           int32(2),
		"ServiceID":                   "7971f918-a847-4430-9279-4a52d1fe1167",
		"Service":                     f.add(f.serviceProps()),
	})

	reg, err := toIUpdateServiceRegistration(regMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateServiceRegistration error: %v", err)
	}
	if reg.IsPendingRegistrationWithAU || reg.RegistrationState != 2 ||
		reg.ServiceID != "7971f918-a847-4430-9279-4a52d1fe1167" {
		t.Fatalf("registration fields = %+v", reg)
	}
	if reg.Service == nil || reg.Service.Name != "Microsoft Update" {
		t.Fatalf("registration Service = %+v", reg.Service)
	}
}

func TestIUpdateServiceRegistration_MockMissingServiceID(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	regMock := f.add(map[string]interface{}{
		"IsPendingRegistrationWithAU": false,
		"RegistrationState":           int32(2),
	})

	if _, err := toIUpdateServiceRegistration(regMock.dispatch()); err == nil {
		t.Fatal("expected error when ServiceID is missing")
	}
}

func TestIUpdateServiceManager_MockMethods(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	serviceMock := f.add(f.serviceProps())
	regMock := f.add(map[string]interface{}{
		"IsPendingRegistrationWithAU": true,
		"RegistrationState":           int32(1),
		"ServiceID":                   "new-service-id",
		"Service":                     serviceMock,
	})
	managerMock := f.add(map[string]interface{}{
		"Services":                 f.addItems([]interface{}{serviceMock}),
		"ClientApplicationID":      "manager",
		"AddService":               serviceMock,
		"AddService2":              regMock,
		"QueryServiceRegistration": regMock,
		"AddScanPackageService":    serviceMock,
		"RegisterServiceWithAU":    nil,
		"RemoveService":            nil,
		"UnregisterServiceWithAU":  nil,
		"SetOption":                nil,
	})

	manager, err := toIUpdateServiceManager(managerMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateServiceManager error: %v", err)
	}
	if manager.ClientApplicationID != "manager" || len(manager.Services) != 1 || manager.Services[0].Name != "Microsoft Update" {
		t.Fatalf("manager fields = %+v", manager)
	}

	reg, err := manager.QueryServiceRegistration("new-service-id")
	if err != nil || reg.ServiceID != "new-service-id" || !reg.IsPendingRegistrationWithAU || reg.RegistrationState != 1 {
		t.Fatalf("QueryServiceRegistration = %+v, err = %v", reg, err)
	}
	if calls := managerMock.methodCalls("QueryServiceRegistration"); len(calls) != 1 || calls[0].Args[0] != "new-service-id" {
		t.Fatalf("QueryServiceRegistration args = %+v", calls)
	}
	reg2, err := manager.AddService2("new-service-id", int32(7), "C:\\auth.cab")
	if err != nil || reg2.ServiceID != "new-service-id" {
		t.Fatalf("AddService2 = %+v, err = %v", reg2, err)
	}
	if calls := managerMock.methodCalls("AddService2"); len(calls) != 1 || calls[0].Args[0] != "new-service-id" ||
		calls[0].Args[1] != int32(7) || calls[0].Args[2] != "C:\\auth.cab" {
		t.Fatalf("AddService2 args = %+v", calls)
	}
	service, err := manager.AddService("service-id", "C:\\auth.cab")
	if err != nil || service.Name != "Microsoft Update" {
		t.Fatalf("AddService = %+v, err = %v", service, err)
	}
	scanService, err := manager.AddScanPackageService("scan", "C:\\scan.cab", 0)
	if err != nil || scanService.Name != "Microsoft Update" {
		t.Fatalf("AddScanPackageService = %+v, err = %v", scanService, err)
	}
	if calls := managerMock.methodCalls("AddScanPackageService"); len(calls) != 1 || calls[0].Args[0] != "scan" ||
		calls[0].Args[1] != "C:\\scan.cab" || calls[0].Args[2] != int32(0) {
		t.Fatalf("AddScanPackageService args = %+v", calls)
	}
	if err := manager.RegisterServiceWithAU("service-id"); err != nil {
		t.Fatalf("RegisterServiceWithAU error: %v", err)
	}
	if err := manager.UnregisterServiceWithAU("service-id"); err != nil {
		t.Fatalf("UnregisterServiceWithAU error: %v", err)
	}
	if err := manager.RemoveService("service-id"); err != nil {
		t.Fatalf("RemoveService error: %v", err)
	}
	if err := manager.SetOption("AllowUserSelection", int32(1)); err != nil {
		t.Fatalf("SetOption error: %v", err)
	}
	if calls := managerMock.methodCalls("SetOption"); len(calls) != 1 || calls[0].Args[0] != "AllowUserSelection" || calls[0].Args[1] != int32(1) {
		t.Fatalf("SetOption args = %+v", calls)
	}
	if err := manager.PutClientApplicationID("new-manager"); err != nil || manager.ClientApplicationID != "new-manager" {
		t.Fatalf("PutClientApplicationID err = %v", err)
	}
}

func TestIUpdateHistoryEntry_MockCategories(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	entryMock := f.historyEntry()

	entry, err := toIUpdateHistoryEntry(entryMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateHistoryEntry error: %v", err)
	}
	if len(entry.Categories) != 1 || entry.Categories[0].Name != "Test Category" {
		t.Fatalf("Categories = %+v", entry.Categories)
	}

	props := f.historyEntryProps()
	delete(props, "Categories")
	entryWithoutCategories, err := toIUpdateHistoryEntry(f.add(props).dispatch())
	if err != nil {
		t.Fatalf("toIUpdateHistoryEntry should tolerate absent Categories: %v", err)
	}
	if entryWithoutCategories.Categories != nil {
		t.Fatalf("Categories should stay nil when absent: %+v", entryWithoutCategories.Categories)
	}
}

func TestIUpdateDownloadContent_MockDeltaCompressed(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	contentMock := f.downloadContent()

	content, err := toIUpdateDownloadContent(contentMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateDownloadContent error: %v", err)
	}
	if content.DownloadUrl != "http://example/update.cab" || !content.IsDeltaCompressedContent {
		t.Fatalf("content fields = %+v", content)
	}

	props := f.downloadContentProps()
	delete(props, "IsDeltaCompressedContent")
	plainContent, err := toIUpdateDownloadContent(f.add(props).dispatch())
	if err != nil {
		t.Fatalf("toIUpdateDownloadContent should tolerate absent IsDeltaCompressedContent: %v", err)
	}
	if plainContent.IsDeltaCompressedContent {
		t.Fatal("IsDeltaCompressedContent should stay false when absent")
	}
}

func TestConversionCycle_MockCategoryAndUpdate(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()

	catChildren := f.addItems(nil)
	catUpdates := f.addItems(nil)
	catMock := f.add(map[string]interface{}{
		"CategoryID":  "cycle-category",
		"Children":    catChildren,
		"Description": "cycle description",
		"Image":       nil,
		"Name":        "Cycle Category",
		"Order":       int32(1),
		"Parent":      nil,
		"Type":        "Company",
		"Updates":     catUpdates,
	})
	updateProps := f.updateProps()
	updateProps["Categories"] = f.addItems([]interface{}{catMock})
	updateMock := f.add(updateProps)

	// Wire the cycles after construction. Replacing values of already
	// registered keys is safe; adding new keys would not register dispids.
	// category.Parent -> itself, category.Children[0] -> itself,
	// category.Updates[0] -> update, update.Categories[0] -> category.
	catMock.state.props["Parent"] = catMock
	catChildren.state.props["Count"] = int32(1)
	catChildren.state.items = []interface{}{catMock}
	catUpdates.state.props["Count"] = int32(1)
	catUpdates.state.items = []interface{}{updateMock}

	category, err := toICategory(catMock.dispatch())
	if err != nil {
		t.Fatalf("toICategory on cyclic graph error: %v", err)
	}
	if category.Name != "Cycle Category" || category.Parent != category {
		t.Fatalf("category self-parent cycle not resolved: %+v", category)
	}
	if len(category.Children) != 1 || category.Children[0] != category {
		t.Fatalf("Children cycle = %+v", category.Children)
	}
	if len(category.Updates) != 1 {
		t.Fatalf("category.Updates = %+v", category.Updates)
	}
	update := category.Updates[0]
	// The cached update was registered before its properties were read, so it
	// must be fully populated once the top-level conversion returns.
	if update.Title != "Test Update" || update.Identity == nil {
		t.Fatalf("cyclic update not fully populated: %+v", update)
	}
	if len(update.Categories) != 1 || update.Categories[0] != category {
		t.Fatalf("update -> category cycle = %+v", update.Categories)
	}

	// The same graph converted from the update side must also terminate.
	fromUpdate, err := toIUpdate(updateMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdate on cyclic graph error: %v", err)
	}
	if len(fromUpdate.Categories) != 1 || fromUpdate.Categories[0].Updates[0] != fromUpdate {
		t.Fatalf("update-rooted cycle = %+v", fromUpdate.Categories)
	}
}

func TestToWindowsDriverUpdate_MockFull(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	driverDate := time.Date(2023, 8, 15, 0, 0, 0, 0, time.UTC)
	driverProps := map[string]interface{}{
		"DeviceProblemNumber": int32(28),
		"DeviceStatus":        int32(0x01802400),
		"DriverClass":         "Net",
		"DriverHardwareID":    "PCI\\VEN_8086",
		"DriverManufacturer":  "Intel",
		"DriverModel":         "Ethernet Connection",
		"DriverProvider":      "Intel Corporation",
		"DriverVerDate":       driverDate,
	}
	entryMock := f.add(driverProps)
	props := f.updateProps()
	for name, value := range driverProps {
		props[name] = value
	}
	props["Type"] = UpdateTypeDriver
	props["WindowsDriverUpdateEntries"] = f.addItems([]interface{}{entryMock})
	updateMock := f.add(props)

	update, err := toIUpdate(updateMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdate error: %v", err)
	}
	wdu, err := update.ToWindowsDriverUpdate()
	if err != nil || wdu == nil {
		t.Fatalf("ToWindowsDriverUpdate = %+v, err = %v", wdu, err)
	}
	if wdu.IUpdate != update {
		t.Fatal("IWindowsDriverUpdate must embed the original IUpdate")
	}
	if wdu.DeviceProblemNumber != 28 || wdu.DeviceStatus != 0x01802400 || wdu.DriverClass != "Net" ||
		wdu.DriverHardwareID != "PCI\\VEN_8086" || wdu.DriverManufacturer != "Intel" ||
		wdu.DriverModel != "Ethernet Connection" || wdu.DriverProvider != "Intel Corporation" {
		t.Fatalf("driver fields = %+v", wdu)
	}
	if wdu.DriverVerDate == nil || !wdu.DriverVerDate.Equal(driverDate) {
		t.Fatalf("DriverVerDate = %v", wdu.DriverVerDate)
	}
	if len(wdu.WindowsDriverUpdateEntries) != 1 {
		t.Fatalf("WindowsDriverUpdateEntries = %+v", wdu.WindowsDriverUpdateEntries)
	}
	entry := wdu.WindowsDriverUpdateEntries[0]
	if entry.DriverClass != "Net" || entry.DriverProvider != "Intel Corporation" ||
		entry.DriverVerDate == nil || !entry.DriverVerDate.Equal(driverDate) {
		t.Fatalf("driver entry = %+v", entry)
	}
	// IWindowsDriverUpdate2/3/5 optional fields from updateProps values.
	if !wdu.RebootRequired2 || !wdu.IsPresent2 || !wdu.BrowseOnly2 {
		t.Fatalf("optional bool driver fields = %+v", wdu)
	}
	if wdu.AutoDownload2 != AutoDownloadModeAlwaysAutoDownload || wdu.AutoSelection2 != AutoSelectionModeAlwaysAutoSelect {
		t.Fatalf("optional enum driver fields = %d/%d", wdu.AutoDownload2, wdu.AutoSelection2)
	}
}

func TestToWindowsDriverUpdate_MockOptionalPropertiesAbsent(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	props := f.updateProps()
	props["DeviceProblemNumber"] = int32(0)
	props["DeviceStatus"] = int32(0)
	props["DriverClass"] = ""
	props["DriverHardwareID"] = ""
	props["DriverManufacturer"] = ""
	props["DriverModel"] = ""
	props["DriverProvider"] = ""
	props["DriverVerDate"] = nil
	for _, name := range []string{"RebootRequired", "IsPresent", "BrowseOnly", "AutoDownload", "AutoSelection", "WindowsDriverUpdateEntries"} {
		delete(props, name)
	}
	update, err := toIUpdate(f.add(props).dispatch())
	if err != nil {
		t.Fatalf("toIUpdate error: %v", err)
	}
	wdu, err := update.ToWindowsDriverUpdate()
	if err != nil || wdu == nil {
		t.Fatalf("ToWindowsDriverUpdate = %+v, err = %v", wdu, err)
	}
	if wdu.RebootRequired2 || wdu.IsPresent2 || wdu.BrowseOnly2 || wdu.AutoDownload2 != 0 || wdu.AutoSelection2 != 0 {
		t.Fatalf("absent optional driver fields must stay zero: %+v", wdu)
	}
	if wdu.WindowsDriverUpdateEntries != nil || wdu.DriverVerDate != nil {
		t.Fatalf("absent entries/date must stay nil: %+v", wdu)
	}
}

func TestToWindowsDriverUpdate_MockNonDriver(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	update, err := toIUpdate(f.add(f.updateProps()).dispatch())
	if err != nil {
		t.Fatalf("toIUpdate error: %v", err)
	}
	wdu, err := update.ToWindowsDriverUpdate()
	if err != nil || wdu != nil {
		t.Fatalf("non-driver update must convert to nil, nil; got %+v, err = %v", wdu, err)
	}
}

func TestIWebProxy_MockSetters(t *testing.T) {
	// PutBypassList builds a real Microsoft.Update.StringColl via COM.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole.CoInitialize(0)
	defer ole.CoUninitialize()
	f := &mockFixture{}
	defer f.cleanup()
	proxyMock := f.add(map[string]interface{}{
		"Address":                      "proxy.example:8080",
		"AutoDetect":                   true,
		"BypassList":                   f.stringColl("localhost", "*.internal"),
		"BypassProxyOnLocal":           true,
		"ReadOnly":                     false,
		"UserName":                     "proxy-user",
		"SetPassword":                  nil,
		"PromptForCredentials":         nil,
		"PromptForCredentialsFromHwnd": nil,
	})

	proxy, err := toIWebProxy(proxyMock.dispatch())
	if err != nil {
		t.Fatalf("toIWebProxy error: %v", err)
	}
	if proxy.Address != "proxy.example:8080" || !proxy.AutoDetect || !proxy.BypassProxyOnLocal ||
		proxy.ReadOnly || proxy.UserName != "proxy-user" || len(proxy.BypassList) != 2 {
		t.Fatalf("proxy fields = %+v", proxy)
	}

	if err := proxy.PutAddress("new.example:3128"); err != nil || proxy.Address != "new.example:3128" ||
		proxyMock.put("Address") != "new.example:3128" {
		t.Fatalf("PutAddress err = %v, field = %q", err, proxy.Address)
	}
	if err := proxy.PutAutoDetect(false); err != nil || proxy.AutoDetect || proxyMock.put("AutoDetect") != false {
		t.Fatalf("PutAutoDetect err = %v, field = %v", err, proxy.AutoDetect)
	}
	if err := proxy.PutBypassProxyOnLocal(false); err != nil || proxy.BypassProxyOnLocal ||
		proxyMock.put("BypassProxyOnLocal") != false {
		t.Fatalf("PutBypassProxyOnLocal err = %v, field = %v", err, proxy.BypassProxyOnLocal)
	}
	if err := proxy.PutUserName("new-user"); err != nil || proxy.UserName != "new-user" ||
		proxyMock.put("UserName") != "new-user" {
		t.Fatalf("PutUserName err = %v, field = %q", err, proxy.UserName)
	}

	// PutBypassList builds a real Microsoft.Update.StringColl and hands its
	// dispatch to the proxy, then releases its own reference. The mock retains
	// the pointer (AddRef), so decoding it back here is still valid and verifies
	// the collection contents.
	if err := proxy.PutBypassList([]string{"localhost", "10.*"}); err != nil {
		t.Fatalf("PutBypassList error: %v", err)
	}
	if len(proxy.BypassList) != 2 || proxy.BypassList[1] != "10.*" {
		t.Fatalf("BypassList field = %v", proxy.BypassList)
	}
	listPtr, ok := proxyMock.put("BypassList").(uintptr)
	if !ok || listPtr == 0 {
		t.Fatalf("PutBypassList should record a dispatch pointer, got %T", proxyMock.put("BypassList"))
	}
	listColl, err := toIStringCollection((*ole.IDispatch)(unsafe.Pointer(listPtr)))
	if err != nil {
		t.Fatalf("decoding bypass list collection error: %v", err)
	}
	listValues, err := listColl.ToSlice()
	if err != nil || len(listValues) != 2 || listValues[0] != "localhost" || listValues[1] != "10.*" {
		t.Fatalf("bypass list collection = %v, err = %v", listValues, err)
	}

	if err := proxy.SetPassword("secret"); err != nil {
		t.Fatalf("SetPassword error: %v", err)
	}
	if calls := proxyMock.methodCalls("SetPassword"); len(calls) != 1 || calls[0].Args[0] != "secret" {
		t.Fatalf("SetPassword args = %+v", calls)
	}

	if err := proxy.PromptForCredentials(nil, "title"); err != nil {
		t.Fatalf("PromptForCredentials(nil) error: %v", err)
	}
	parentMock := f.add(map[string]interface{}{})
	if err := proxy.PromptForCredentials(parentMock.dispatch(), "title"); err != nil {
		t.Fatalf("PromptForCredentials error: %v", err)
	}
	calls := proxyMock.methodCalls("PromptForCredentials")
	if len(calls) != 2 || calls[0].Args[0] != uintptr(0) || calls[0].Args[1] != "title" ||
		calls[1].Args[0] != uintptr(unsafe.Pointer(parentMock)) || calls[1].Args[1] != "title" {
		t.Fatalf("PromptForCredentials args = %+v", calls)
	}

	if err := proxy.PromptForCredentialsFromHwnd(0x12345, "title"); err != nil {
		t.Fatalf("PromptForCredentialsFromHwnd error: %v", err)
	}
	if calls := proxyMock.methodCalls("PromptForCredentialsFromHwnd"); len(calls) != 1 ||
		calls[0].Args[0] != uint64(0x12345) || calls[0].Args[1] != "title" {
		t.Fatalf("PromptForCredentialsFromHwnd args = %+v", calls)
	}
}

// enumColl builds a read-only collection mock that also answers _NewEnum with
// an IUnknown enumerator, matching the real WUA collection shape.
func (f *mockFixture) enumColl(items []interface{}) *mockDispatch {
	m := f.add(map[string]interface{}{
		"Count":    int32(len(items)),
		"Item":     nil,
		"_NewEnum": f.add(map[string]interface{}{}).unknown(),
	})
	m.state.items = items
	return m
}

func TestReadOnlyCollections_Mock(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()

	catCollMock := f.enumColl([]interface{}{f.category()})
	catColl, err := toICategoryCollection(catCollMock.dispatch())
	if err != nil || catColl.Count != 1 {
		t.Fatalf("toICategoryCollection = %+v, err = %v", catColl, err)
	}
	cat, err := catColl.Item(0)
	if err != nil || cat.Name != "Test Category" {
		t.Fatalf("ICategoryCollection.Item = %+v, err = %v", cat, err)
	}
	if cats, err := catColl.ToSlice(); err != nil || len(cats) != 1 || cats[0].Name != "Test Category" {
		t.Fatalf("ICategoryCollection.ToSlice = %+v, err = %v", cats, err)
	}
	if catColl.GetDispatch() != catCollMock.dispatch() {
		t.Fatal("ICategoryCollection.GetDispatch mismatch")
	}
	if enum, err := catColl.NewEnum(); err != nil || enum == nil {
		t.Fatalf("ICategoryCollection.NewEnum = %v, err = %v", enum, err)
	}

	contentCollMock := f.enumColl([]interface{}{f.downloadContent()})
	contentColl, err := toIUpdateDownloadContentCollection(contentCollMock.dispatch())
	if err != nil || contentColl.Count != 1 {
		t.Fatalf("toIUpdateDownloadContentCollection = %+v, err = %v", contentColl, err)
	}
	content, err := contentColl.Item(0)
	if err != nil || content.DownloadUrl != "http://example/update.cab" {
		t.Fatalf("IUpdateDownloadContentCollection.Item = %+v, err = %v", content, err)
	}
	if contents, err := contentColl.ToSlice(); err != nil || len(contents) != 1 {
		t.Fatalf("IUpdateDownloadContentCollection.ToSlice = %+v, err = %v", contents, err)
	}
	if contentColl.GetDispatch() != contentCollMock.dispatch() {
		t.Fatal("IUpdateDownloadContentCollection.GetDispatch mismatch")
	}
	if enum, err := contentColl.NewEnum(); err != nil || enum == nil {
		t.Fatalf("IUpdateDownloadContentCollection.NewEnum = %v, err = %v", enum, err)
	}

	exceptionCollMock := f.enumColl([]interface{}{f.exception()})
	exceptionColl, err := toIUpdateExceptionCollection(exceptionCollMock.dispatch())
	if err != nil || exceptionColl.Count != 1 {
		t.Fatalf("toIUpdateExceptionCollection = %+v, err = %v", exceptionColl, err)
	}
	exception, err := exceptionColl.Item(0)
	if err != nil || exception.Message != "warning message" {
		t.Fatalf("IUpdateExceptionCollection.Item = %+v, err = %v", exception, err)
	}
	if exceptions, err := exceptionColl.ToSlice(); err != nil || len(exceptions) != 1 {
		t.Fatalf("IUpdateExceptionCollection.ToSlice = %+v, err = %v", exceptions, err)
	}
	if exceptionColl.GetDispatch() != exceptionCollMock.dispatch() {
		t.Fatal("IUpdateExceptionCollection.GetDispatch mismatch")
	}
	if enum, err := exceptionColl.NewEnum(); err != nil || enum == nil {
		t.Fatalf("IUpdateExceptionCollection.NewEnum = %v, err = %v", enum, err)
	}

	historyCollMock := f.enumColl([]interface{}{f.historyEntry()})
	historyColl, err := toIUpdateHistoryEntryCollection(historyCollMock.dispatch())
	if err != nil || historyColl.Count != 1 {
		t.Fatalf("toIUpdateHistoryEntryCollection = %+v, err = %v", historyColl, err)
	}
	entry, err := historyColl.Item(0)
	if err != nil || entry.Title == "" {
		t.Fatalf("IUpdateHistoryEntryCollection.Item = %+v, err = %v", entry, err)
	}
	if entries, err := historyColl.ToSlice(); err != nil || len(entries) != 1 {
		t.Fatalf("IUpdateHistoryEntryCollection.ToSlice = %+v, err = %v", entries, err)
	}
	if historyColl.GetDispatch() != historyCollMock.dispatch() {
		t.Fatal("IUpdateHistoryEntryCollection.GetDispatch mismatch")
	}
	if enum, err := historyColl.NewEnum(); err != nil || enum == nil {
		t.Fatalf("IUpdateHistoryEntryCollection.NewEnum = %v, err = %v", enum, err)
	}

	serviceCollMock := f.enumColl([]interface{}{f.add(f.serviceProps())})
	serviceColl, err := toIUpdateServiceCollection(serviceCollMock.dispatch())
	if err != nil || serviceColl.Count != 1 {
		t.Fatalf("toIUpdateServiceCollection = %+v, err = %v", serviceColl, err)
	}
	service, err := serviceColl.Item(0)
	if err != nil || service.Name != "Microsoft Update" {
		t.Fatalf("IUpdateServiceCollection.Item = %+v, err = %v", service, err)
	}
	if services, err := serviceColl.ToSlice(); err != nil || len(services) != 1 {
		t.Fatalf("IUpdateServiceCollection.ToSlice = %+v, err = %v", services, err)
	}
	if serviceColl.GetDispatch() != serviceCollMock.dispatch() {
		t.Fatal("IUpdateServiceCollection.GetDispatch mismatch")
	}
	if enum, err := serviceColl.NewEnum(); err != nil || enum == nil {
		t.Fatalf("IUpdateServiceCollection.NewEnum = %v, err = %v", enum, err)
	}

	driverEntryMock := f.add(map[string]interface{}{
		"DeviceProblemNumber": int32(0),
		"DeviceStatus":        int32(0),
		"DriverClass":         "Net",
		"DriverHardwareID":    "PCI\\VEN_8086",
		"DriverManufacturer":  "Intel",
		"DriverModel":         "Ethernet Connection",
		"DriverProvider":      "Intel Corporation",
		"DriverVerDate":       time.Date(2023, 8, 15, 0, 0, 0, 0, time.UTC),
	})
	driverEntryCollMock := f.enumColl([]interface{}{driverEntryMock})
	driverEntryColl, err := toIWindowsDriverUpdateEntryCollection(driverEntryCollMock.dispatch())
	if err != nil || driverEntryColl.Count != 1 {
		t.Fatalf("toIWindowsDriverUpdateEntryCollection = %+v, err = %v", driverEntryColl, err)
	}
	driverEntry, err := driverEntryColl.Item(0)
	if err != nil || driverEntry.DriverClass != "Net" {
		t.Fatalf("IWindowsDriverUpdateEntryCollection.Item = %+v, err = %v", driverEntry, err)
	}
	if driverEntries, err := driverEntryColl.ToSlice(); err != nil || len(driverEntries) != 1 {
		t.Fatalf("IWindowsDriverUpdateEntryCollection.ToSlice = %+v, err = %v", driverEntries, err)
	}
	if driverEntryColl.GetDispatch() != driverEntryCollMock.dispatch() {
		t.Fatal("IWindowsDriverUpdateEntryCollection.GetDispatch mismatch")
	}
	if enum, err := driverEntryColl.NewEnum(); err != nil || enum == nil {
		t.Fatalf("IWindowsDriverUpdateEntryCollection.NewEnum = %v, err = %v", enum, err)
	}

	emptyColl, err := toICategoryCollection(f.enumColl(nil).dispatch())
	if err != nil || emptyColl.Count != 0 {
		t.Fatalf("empty collection = %+v, err = %v", emptyColl, err)
	}
	if empty, err := emptyColl.ToSlice(); err != nil || len(empty) != 0 {
		t.Fatalf("empty ToSlice = %+v, err = %v", empty, err)
	}
}

func TestIUpdateEx_Mock(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	props := f.updateProps()
	props["ExtendedStaticProperty"] = "static-value"
	props["EvaluateExtendedDynamicProperty"] = true
	updateMock := f.add(props)
	update, err := toIUpdate(updateMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdate error: %v", err)
	}
	ex := update.ToUpdateEx()
	if ex.IUpdate != update {
		t.Fatal("IUpdateEx must embed the original update")
	}
	static, err := ex.GetExtendedStaticProperty("SomeStaticProperty")
	if err != nil || static != "static-value" {
		t.Fatalf("GetExtendedStaticProperty = %v, err = %v", static, err)
	}
	dynamic, err := ex.EvaluateExtendedDynamicProperty("IsApplicable")
	if err != nil || dynamic != true {
		t.Fatalf("EvaluateExtendedDynamicProperty = %v, err = %v", dynamic, err)
	}
	if calls := updateMock.methodCalls("EvaluateExtendedDynamicProperty"); len(calls) != 1 || calls[0].Args[0] != "IsApplicable" {
		t.Fatalf("EvaluateExtendedDynamicProperty args = %+v", calls)
	}

	plain, err := toIUpdate(f.add(f.updateProps()).dispatch())
	if err != nil {
		t.Fatalf("toIUpdate error: %v", err)
	}
	if _, err := plain.ToUpdateEx().GetExtendedStaticProperty("SomeStaticProperty"); err == nil {
		t.Fatal("GetExtendedStaticProperty should fail when the agent lacks IUpdateEx")
	}
	if _, err := plain.ToUpdateEx().EvaluateExtendedDynamicProperty("IsApplicable"); err == nil {
		t.Fatal("EvaluateExtendedDynamicProperty should fail when the agent lacks IUpdateEx")
	}
}

func TestIInvalidProductLicenseException_Mock(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	licenseMock := f.add(map[string]interface{}{
		"Context": int32(1),
		"HResult": int32(-2147024891),
		"Message": "invalid license",
		"Product": "Windows",
	})
	base, err := toIUpdateException(licenseMock.dispatch())
	if err != nil {
		t.Fatalf("toIUpdateException error: %v", err)
	}
	license, err := base.ToInvalidProductLicenseException()
	if err != nil || license == nil {
		t.Fatalf("ToInvalidProductLicenseException = %+v, err = %v", license, err)
	}
	if license.IUpdateException != base || license.Product != "Windows" {
		t.Fatalf("license exception = %+v", license)
	}

	plain, err := toIUpdateException(f.exception().dispatch())
	if err != nil {
		t.Fatalf("toIUpdateException error: %v", err)
	}
	if got, err := plain.ToInvalidProductLicenseException(); err != nil || got != nil {
		t.Fatalf("plain exception must convert to nil, nil; got %+v, err = %v", got, err)
	}
}

func TestCallbackArgs_Mock(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	downloadProgressMock := f.add(map[string]interface{}{
		"CurrentUpdateBytesDownloaded": int64(100),
		"CurrentUpdateBytesToDownload": int64(200),
		"CurrentUpdateDownloadPhase":   int32(1),
		"CurrentUpdateIndex":           int32(0),
		"CurrentUpdatePercentComplete": int32(50),
		"PercentComplete":              int32(25),
		"TotalBytesDownloaded":         int64(100),
		"TotalBytesToDownload":         int64(400),
	})
	downloadArgsMock := f.add(map[string]interface{}{"Progress": downloadProgressMock})
	downloadArgs, err := toIDownloadProgressChangedCallbackArgs(downloadArgsMock.dispatch())
	if err != nil {
		t.Fatalf("toIDownloadProgressChangedCallbackArgs error: %v", err)
	}
	if downloadArgs.Progress == nil || downloadArgs.Progress.PercentComplete != 25 ||
		downloadArgs.Progress.CurrentUpdateBytesDownloaded != 100 {
		t.Fatalf("download callback args = %+v", downloadArgs)
	}

	installationProgressMock := f.add(map[string]interface{}{
		"CurrentUpdateIndex":           int32(1),
		"CurrentUpdatePercentComplete": int32(80),
		"PercentComplete":              int32(60),
	})
	installationArgsMock := f.add(map[string]interface{}{"Progress": installationProgressMock})
	installationArgs, err := toIInstallationProgressChangedCallbackArgs(installationArgsMock.dispatch())
	if err != nil {
		t.Fatalf("toIInstallationProgressChangedCallbackArgs error: %v", err)
	}
	if installationArgs.Progress == nil || installationArgs.Progress.PercentComplete != 60 ||
		installationArgs.Progress.CurrentUpdateIndex != 1 {
		t.Fatalf("installation callback args = %+v", installationArgs)
	}

	emptyArgs, err := toIDownloadProgressChangedCallbackArgs(f.add(map[string]interface{}{"Progress": nil}).dispatch())
	if err != nil || emptyArgs.Progress != nil {
		t.Fatalf("absent progress = %+v, err = %v", emptyArgs, err)
	}
}

func TestIInstallationAgent_MockMethods(t *testing.T) {
	// NewStringCollection builds a real Microsoft.Update.StringColl via COM.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole.CoInitialize(0)
	defer ole.CoUninitialize()
	f := &mockFixture{}
	defer f.cleanup()
	agentMock := f.add(map[string]interface{}{"RecordInstallationResult": nil})
	agent, err := toIInstallationAgent(agentMock.dispatch())
	if err != nil || agent == nil {
		t.Fatalf("toIInstallationAgent = %+v, err = %v", agent, err)
	}
	if err := agent.RecordInstallationResult("cookie-1", int32(-2147024891), nil); err != nil {
		t.Fatalf("RecordInstallationResult error: %v", err)
	}
	calls := agentMock.methodCalls("RecordInstallationResult")
	if len(calls) != 1 || calls[0].Args[0] != "cookie-1" || calls[0].Args[1] != int32(-2147024891) ||
		calls[0].Args[2] != uintptr(0) {
		t.Fatalf("RecordInstallationResult args = %+v", calls)
	}

	data, err := NewStringCollection()
	if err != nil {
		t.Fatalf("NewStringCollection error: %v", err)
	}
	if _, err := data.Add("report"); err != nil {
		t.Fatalf("Add error: %v", err)
	}
	if err := agent.RecordInstallationResult("cookie-2", 0, data); err != nil {
		t.Fatalf("RecordInstallationResult with data error: %v", err)
	}
	calls = agentMock.methodCalls("RecordInstallationResult")
	if len(calls) != 2 || calls[1].Args[0] != "cookie-2" || calls[1].Args[1] != int32(0) {
		t.Fatalf("RecordInstallationResult args = %+v", calls)
	}
	dataPtr, ok := calls[1].Args[2].(uintptr)
	if !ok || dataPtr == 0 {
		t.Fatalf("reporting data should be a dispatch pointer, got %T", calls[1].Args[2])
	}
	decoded, err := toIStringCollection((*ole.IDispatch)(unsafe.Pointer(dataPtr)))
	if err != nil {
		t.Fatalf("decoding reporting data error: %v", err)
	}
	values, err := decoded.ToSlice()
	if err != nil || len(values) != 1 || values[0] != "report" {
		t.Fatalf("reporting data = %v, err = %v", values, err)
	}
}

func TestNewInstallationAgent_LiveCOM(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole.CoInitialize(0)
	defer ole.CoUninitialize()
	agent, err := NewInstallationAgent()
	if err != nil {
		t.Skipf("InstallationAgent COM object unavailable in this environment: %v", err)
	}
	if agent == nil || agent.disp == nil {
		t.Fatal("NewInstallationAgent returned an empty agent")
	}
}

func TestIUpdateLockdown_Mock(t *testing.T) {
	f := &mockFixture{}
	defer f.cleanup()
	lm := newMockLockdown(hrSOK)
	lockdown, err := toIUpdateLockdown(lm.unknown())
	if err != nil || lockdown == nil {
		t.Fatalf("toIUpdateLockdown = %+v, err = %v", lockdown, err)
	}
	if err := lockdown.LockDown(UpdateLockdownOptionUloForWebsiteAccess); err != nil {
		t.Fatalf("LockDown error: %v", err)
	}
	if len(lm.flags) != 1 || lm.flags[0] != UpdateLockdownOptionUloForWebsiteAccess {
		t.Fatalf("recorded LockDown flags = %v", lm.flags)
	}
	lm.hr = hrMockNotImpl
	if err := lockdown.LockDown(UpdateLockdownOptionUloForWebsiteAccess); err == nil {
		t.Fatal("LockDown should propagate a failing HRESULT")
	}

	// QueryInterface for IUpdateLockdown succeeds on an object that supports
	// it; the session accessor wraps the returned pointer.
	sessionOnLockdown := &IUpdateSession{disp: (*ole.IDispatch)(unsafe.Pointer(lm))}
	got, err := sessionOnLockdown.UpdateLockdown()
	if err != nil || got == nil || got.unknown != lm.unknown() {
		t.Fatalf("UpdateLockdown = %+v, err = %v", got, err)
	}

	// A plain IDispatch session does not support IUpdateLockdown.
	session, err := toIUpdateSession(f.add(f.sessionProps()).dispatch())
	if err != nil {
		t.Fatalf("toIUpdateSession error: %v", err)
	}
	if _, err := session.UpdateLockdown(); err == nil {
		t.Fatal("UpdateLockdown should fail when the session lacks IUpdateLockdown")
	}
}

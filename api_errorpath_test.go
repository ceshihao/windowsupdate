//go:build !windows
// +build !windows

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
	"math"
	"testing"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// On non-Windows platforms go-ole implements every IDispatch operation as a
// stub returning E_NOTIMPL without dereferencing the (nil) vtable. A non-nil
// zero-value dispatch therefore drives every COM call down its error branch,
// which lets these tests run the real production error paths locally.
// The equivalent success paths are covered on Windows CI by the mock
// IDispatch in mockdispatch_test.go.

func errDispatch() *ole.IDispatch {
	return &ole.IDispatch{}
}

func TestErrDispatch_GetPropertyFails(t *testing.T) {
	if _, err := oleutil.GetProperty(errDispatch(), "Anything"); err == nil {
		t.Fatal("expected E_NOTIMPL from non-windows GetProperty stub")
	}
	if _, err := oleutil.PutProperty(errDispatch(), "Anything", int32(1)); err == nil {
		t.Fatal("expected E_NOTIMPL from non-windows PutProperty stub")
	}
	if _, err := oleutil.CallMethod(errDispatch(), "Anything"); err == nil {
		t.Fatal("expected E_NOTIMPL from non-windows CallMethod stub")
	}
}

func TestIUpdate_NewAPIs_ErrorPaths(t *testing.T) {
	update := &IUpdate{disp: errDispatch(), Type: UpdateTypeSoftware}
	if update.Type != UpdateTypeSoftware {
		t.Fatal("Type field not set")
	}
	if err := update.AcceptEula(); err == nil {
		t.Error("AcceptEula should fail on error dispatch")
	}
	if err := update.CopyToCache(nil); err == nil {
		t.Error("CopyToCache(nil) should fail on error dispatch")
	}
	if err := update.CopyFromCache("C:\\cache", true); err == nil {
		t.Error("CopyFromCache should fail on error dispatch")
	}
	if err := update.PutIsHidden(true); err == nil {
		t.Error("PutIsHidden should fail on error dispatch")
	}
	if update.IsHidden {
		t.Error("PutIsHidden must not update the field on failure")
	}
}

func TestIStringCollection_NewAPIs_ErrorPaths(t *testing.T) {
	sc := &IStringCollection{disp: errDispatch(), Count: 1}
	if _, err := sc.Copy(); err == nil {
		t.Error("Copy should fail on error dispatch")
	}
	if err := sc.PutItem(0, "value"); err == nil {
		t.Error("PutItem should fail on error dispatch")
	}
	if _, err := sc.Item(0); err == nil {
		t.Error("Item should fail on error dispatch")
	}
	if _, err := sc.Add("value"); err == nil {
		t.Error("Add should fail on error dispatch")
	}
	if err := sc.Clear(); err == nil {
		t.Error("Clear should fail on error dispatch")
	}
	if err := sc.Insert(0, "value"); err == nil {
		t.Error("Insert should fail on error dispatch")
	}
	if err := sc.RemoveAt(0); err == nil {
		t.Error("RemoveAt should fail on error dispatch")
	}
	if _, err := sc.ToSlice(); err == nil {
		t.Error("ToSlice should fail on error dispatch")
	}
	if sc.Count != 1 {
		t.Error("failed operations must not change Count")
	}
}

func TestIUpdateCollection_NewAPIs_ErrorPaths(t *testing.T) {
	uc := &IUpdateCollection{disp: errDispatch(), Count: 1}
	update := &IUpdate{disp: errDispatch()}
	if err := uc.PutItem(0, update); err == nil {
		t.Error("PutItem should fail on error dispatch")
	}
	if _, err := uc.Item(0); err == nil {
		t.Error("Item should fail on error dispatch")
	}
	if _, err := uc.Add(update); err == nil {
		t.Error("Add should fail on error dispatch")
	}
	if err := uc.Clear(); err == nil {
		t.Error("Clear should fail on error dispatch")
	}
	if _, err := uc.Copy(); err == nil {
		t.Error("Copy should fail on error dispatch")
	}
	if err := uc.Insert(0, update); err == nil {
		t.Error("Insert should fail on error dispatch")
	}
	if err := uc.RemoveAt(0); err == nil {
		t.Error("RemoveAt should fail on error dispatch")
	}
	if _, err := uc.ToSlice(); err == nil {
		t.Error("ToSlice should fail on error dispatch")
	}
	if uc.Count != 1 {
		t.Error("failed operations must not change Count")
	}
}

func TestIUpdateSearcher_NewAPIs_ErrorPaths(t *testing.T) {
	s := &IUpdateSearcher{disp: errDispatch()}
	if err := s.PutCanAutomaticallyUpgradeService(true); err == nil {
		t.Error("PutCanAutomaticallyUpgradeService should fail on error dispatch")
	}
	if s.CanAutomaticallyUpgradeService {
		t.Error("failed put must not change CanAutomaticallyUpgradeService")
	}
	if err := s.PutIgnoreDownloadPriority(true); err == nil {
		t.Error("PutIgnoreDownloadPriority should fail on error dispatch")
	}
	if s.IgnoreDownloadPriority {
		t.Error("failed put must not change IgnoreDownloadPriority")
	}
	if err := s.PutSearchScope(SearchScopeMachineOnly); err == nil {
		t.Error("PutSearchScope should fail on error dispatch")
	}
	if s.SearchScope != SearchScopeDefault {
		t.Error("failed put must not change SearchScope")
	}
	if _, err := s.Search("IsInstalled=0"); err == nil {
		t.Error("Search should fail on error dispatch")
	}
	if _, err := s.QueryHistory(0, 1); err == nil {
		t.Error("QueryHistory should fail on error dispatch")
	}
	if _, err := s.GetTotalHistoryCount(); err == nil {
		t.Error("GetTotalHistoryCount should fail on error dispatch")
	}
	if _, err := s.QueryHistoryAll(); err == nil {
		t.Error("QueryHistoryAll should fail on error dispatch")
	}
	if _, err := s.BeginSearch("IsInstalled=0"); err == nil {
		t.Error("BeginSearch should fail on error dispatch")
	}
	if _, err := s.BeginSearchWithState("IsInstalled=0", "state"); err == nil {
		t.Error("BeginSearchWithState should fail on error dispatch")
	}
	if _, err := s.EndSearch(&ISearchJob{disp: errDispatch()}); err == nil {
		t.Error("EndSearch should fail on error dispatch")
	}
	if _, err := s.EscapeString("a'b"); err == nil {
		t.Error("EscapeString should fail on error dispatch")
	}
}

func TestIUpdateSession_NewAPIs_ErrorPaths(t *testing.T) {
	s := &IUpdateSession{disp: errDispatch(), ClientApplicationID: "old"}
	if err := s.PutClientApplicationID("new"); err == nil {
		t.Error("PutClientApplicationID should fail on error dispatch")
	}
	if s.ClientApplicationID != "old" {
		t.Error("failed put must not change ClientApplicationID")
	}
	if err := s.PutWebProxy(nil); err == nil {
		t.Error("PutWebProxy(nil) should fail on error dispatch")
	}
	if err := s.PutWebProxy(&IWebProxy{disp: errDispatch()}); err == nil {
		t.Error("PutWebProxy should fail on error dispatch")
	}
	if err := s.PutUserLocale(1033); err == nil {
		t.Error("PutUserLocale should fail on error dispatch")
	}
	if s.UserLocale != 0 {
		t.Error("failed put must not change UserLocale")
	}
	if _, err := s.CreateUpdateDownloader(); err == nil {
		t.Error("CreateUpdateDownloader should fail on error dispatch")
	}
	if _, err := s.CreateUpdateInstaller(); err == nil {
		t.Error("CreateUpdateInstaller should fail on error dispatch")
	}
	if _, err := s.CreateUpdateSearcher(); err == nil {
		t.Error("CreateUpdateSearcher should fail on error dispatch")
	}
	if _, err := s.CreateUpdateServiceManager(); err == nil {
		t.Error("CreateUpdateServiceManager should fail on error dispatch")
	}
	if _, err := s.QueryHistory("", 0, 1); err == nil {
		t.Error("QueryHistory should fail on error dispatch")
	}
}

func TestJobs_NewAPIs_ErrorPaths(t *testing.T) {
	sj := &ISearchJob{disp: errDispatch()}
	if _, err := sj.GetAsyncState(); err == nil {
		t.Error("ISearchJob.GetAsyncState should fail on error dispatch")
	}
	dj := &IDownloadJob{disp: errDispatch()}
	if _, err := dj.GetAsyncState(); err == nil {
		t.Error("IDownloadJob.GetAsyncState should fail on error dispatch")
	}
	if _, err := dj.GetIsCompleted(); err == nil {
		t.Error("IDownloadJob.GetIsCompleted should fail on error dispatch")
	}
	if _, err := dj.GetProgress(); err == nil {
		t.Error("IDownloadJob.GetProgress should fail on error dispatch")
	}
	if err := dj.CleanUp(); err == nil {
		t.Error("IDownloadJob.CleanUp should fail on error dispatch")
	}
	if err := dj.RequestAbort(); err == nil {
		t.Error("IDownloadJob.RequestAbort should fail on error dispatch")
	}
	ij := &IInstallationJob{disp: errDispatch()}
	if _, err := ij.GetAsyncState(); err == nil {
		t.Error("IInstallationJob.GetAsyncState should fail on error dispatch")
	}
	if _, err := ij.GetIsCompleted(); err == nil {
		t.Error("IInstallationJob.GetIsCompleted should fail on error dispatch")
	}
	if _, err := ij.GetProgress(); err == nil {
		t.Error("IInstallationJob.GetProgress should fail on error dispatch")
	}
	if err := ij.CleanUp(); err == nil {
		t.Error("IInstallationJob.CleanUp should fail on error dispatch")
	}
	if err := ij.RequestAbort(); err == nil {
		t.Error("IInstallationJob.RequestAbort should fail on error dispatch")
	}
}

func TestIInstallationResult_GetUpdateResultType(t *testing.T) {
	ir := &IInstallationResult{disp: errDispatch()}
	// WUA returns IUpdateInstallationResult (with RebootRequired), not the
	// aggregate IInstallationResult. This assignment must compile.
	var result *IUpdateInstallationResult
	result, err := ir.GetUpdateResult(0)
	if err == nil {
		t.Error("GetUpdateResult should fail on error dispatch")
	}
	if result != nil {
		t.Error("GetUpdateResult should return nil on failure")
	}
}

func TestIUpdateInstaller_NewAPIs_ErrorPaths(t *testing.T) {
	if _, err := toIUpdateInstaller(errDispatch()); err == nil {
		t.Error("toIUpdateInstaller should fail on error dispatch")
	}
	inst := &IUpdateInstaller{disp: errDispatch()}
	if err := inst.PutAttemptCloseAppsIfNecessary(true); err == nil {
		t.Error("PutAttemptCloseAppsIfNecessary should fail on error dispatch")
	}
	if inst.AttemptCloseAppsIfNecessary {
		t.Error("failed put must not change AttemptCloseAppsIfNecessary")
	}
	if _, err := inst.RunWizard("title"); err == nil {
		t.Error("RunWizard should fail on error dispatch")
	}
	if err := inst.PutUpdates(nil); err == nil {
		t.Error("PutUpdates should fail on error dispatch")
	}
	if err := inst.PutParentHwnd(12345); err == nil {
		t.Error("PutParentHwnd should fail on error dispatch")
	}
	if inst.ParentHwnd != 0 {
		t.Error("failed put must not change ParentHwnd")
	}
	if err := inst.PutParentWindow(nil); err == nil {
		t.Error("PutParentWindow(nil) should fail on error dispatch")
	}
	if err := inst.PutParentWindow(&ole.IUnknown{}); err == nil {
		t.Error("PutParentWindow should fail on error dispatch")
	}
	if inst.ParentWindow != nil {
		t.Error("failed put must not change ParentWindow")
	}
	if _, err := inst.BeginInstallWithState(nil, "state"); err == nil {
		t.Error("BeginInstallWithState should fail on error dispatch")
	}
	if _, err := inst.BeginUninstallWithState(nil, nil); err == nil {
		t.Error("BeginUninstallWithState should fail on error dispatch")
	}
	if err := inst.Commit(0); err == nil {
		t.Error("Commit should fail on error dispatch")
	}
	if _, err := inst.Install(nil); err == nil {
		t.Error("Install should fail on error dispatch")
	}
	if _, err := inst.Uninstall(nil); err == nil {
		t.Error("Uninstall should fail on error dispatch")
	}
}

func TestIUpdateDownloader_NewAPIs_ErrorPaths(t *testing.T) {
	if _, err := toIUpdateDownloader(errDispatch()); err == nil {
		t.Error("toIUpdateDownloader should fail on error dispatch")
	}
	d := &IUpdateDownloader{disp: errDispatch()}
	if err := d.PutUpdates(nil); err == nil {
		t.Error("PutUpdates should fail on error dispatch")
	}
	if _, err := d.Download2(nil, DownloadTypeFull); err == nil {
		t.Error("Download2 should fail on error dispatch")
	}
	if _, err := d.BeginDownload2(nil, DownloadTypeUpdateBootstrapper); err == nil {
		t.Error("BeginDownload2 should fail on error dispatch")
	}
	if _, err := d.BeginDownloadWithState(nil, "state"); err == nil {
		t.Error("BeginDownloadWithState should fail on error dispatch")
	}
	if _, err := d.Download(nil); err == nil {
		t.Error("Download should fail on error dispatch")
	}
	if _, err := d.BeginDownload(nil); err == nil {
		t.Error("BeginDownload should fail on error dispatch")
	}
	if _, err := d.EndDownload(&IDownloadJob{disp: errDispatch()}); err == nil {
		t.Error("EndDownload should fail on error dispatch")
	}
}

func TestIAutomaticUpdatesSettings_NewAPIs_ErrorPaths(t *testing.T) {
	if _, err := toIAutomaticUpdatesSettings(errDispatch()); err == nil {
		t.Error("toIAutomaticUpdatesSettings should fail on error dispatch")
	}
	s := &IAutomaticUpdatesSettings{disp: errDispatch()}
	if err := s.PutIncludeRecommendedUpdates(true); err == nil {
		t.Error("PutIncludeRecommendedUpdates should fail on error dispatch")
	}
	if s.IncludeRecommendedUpdates {
		t.Error("failed put must not change IncludeRecommendedUpdates")
	}
	if err := s.PutNonAdministratorsElevated(true); err == nil {
		t.Error("PutNonAdministratorsElevated should fail on error dispatch")
	}
	if s.NonAdministratorsElevated {
		t.Error("failed put must not change NonAdministratorsElevated")
	}
	if err := s.PutFeaturedUpdatesEnabled(true); err == nil {
		t.Error("PutFeaturedUpdatesEnabled should fail on error dispatch")
	}
	if s.FeaturedUpdatesEnabled {
		t.Error("failed put must not change FeaturedUpdatesEnabled")
	}
	hasPermission, err := s.CheckPermission(AutomaticUpdatesUserTypeAuutCurrentUser, AutomaticUpdatesPermissionTypeAuptSetNotificationLevel)
	if err == nil {
		t.Error("CheckPermission should fail on error dispatch")
	}
	if hasPermission {
		t.Error("CheckPermission should return false on failure")
	}
	if err := s.Refresh(); err == nil {
		t.Error("Refresh should fail on error dispatch")
	}
	if err := s.Save(); err == nil {
		t.Error("Save should fail on error dispatch")
	}
}

func TestIUpdateServiceManager_QueryServiceRegistration_ErrorPaths(t *testing.T) {
	sm := &IUpdateServiceManager{disp: errDispatch()}
	if _, err := sm.QueryServiceRegistration("service-id"); err == nil {
		t.Error("QueryServiceRegistration should fail on error dispatch")
	}
	if _, err := toIUpdateServiceRegistration(errDispatch()); err == nil {
		t.Error("toIUpdateServiceRegistration should fail on error dispatch")
	}
}

func TestBatchD_Converters_ErrorPaths(t *testing.T) {
	if _, err := toIUpdateService(errDispatch()); err == nil {
		t.Error("toIUpdateService should fail on error dispatch")
	}
	if _, err := toIUpdateHistoryEntry(errDispatch()); err == nil {
		t.Error("toIUpdateHistoryEntry should fail on error dispatch")
	}
	if _, err := toIUpdateDownloadContent(errDispatch()); err == nil {
		t.Error("toIUpdateDownloadContent should fail on error dispatch")
	}
	if _, err := toByteSliceErr(oleutil.GetProperty(errDispatch(), "ContentValidationCert")); err == nil {
		t.Error("toByteSliceErr should propagate the dispatch error")
	}
	if got := variantToByteSlice(nil); got != nil {
		t.Errorf("variantToByteSlice(nil) = %v, want nil", got)
	}
	if got := variantToByteSlice(&ole.VARIANT{}); got != nil {
		t.Errorf("variantToByteSlice(VT_EMPTY) = %v, want nil", got)
	}
}

func TestConversionState_CacheAndDepth(t *testing.T) {
	state := newConversionState()
	disp := errDispatch()

	// A cache hit must short-circuit before any COM call, which is what makes
	// cyclic category/update graphs terminate.
	cachedCategory := &ICategory{disp: disp, Name: "cached"}
	state.categories[disp] = cachedCategory
	gotCategory, err := toICategoryWithState(disp, state)
	if err != nil || gotCategory != cachedCategory {
		t.Fatalf("category cache hit = %v, err = %v", gotCategory, err)
	}
	cachedUpdate := &IUpdate{disp: disp, Title: "cached"}
	state.updates[disp] = cachedUpdate
	gotUpdate, err := toIUpdateWithState(disp, state)
	if err != nil || gotUpdate != cachedUpdate {
		t.Fatalf("update cache hit = %v, err = %v", gotUpdate, err)
	}

	if got, err := toICategoryWithState(nil, state); err != nil || got != nil {
		t.Fatalf("nil category dispatch = %v, err = %v", got, err)
	}
	if got, err := toIUpdateWithState(nil, state); err != nil || got != nil {
		t.Fatalf("nil update dispatch = %v, err = %v", got, err)
	}

	// The depth backstop returns an uncached partial object without COM calls.
	deepState := newConversionState()
	deepState.depth = maxConversionDepth
	partial, err := toICategoryWithState(disp, deepState)
	if err != nil || partial == nil || partial.Name != "" {
		t.Fatalf("depth-capped category = %+v, err = %v", partial, err)
	}
	if _, ok := deepState.categories[disp]; ok {
		t.Fatal("depth-capped partial must not poison the cache")
	}
	partialUpdate, err := toIUpdateWithState(disp, deepState)
	if err != nil || partialUpdate == nil || partialUpdate.Title != "" {
		t.Fatalf("depth-capped update = %+v, err = %v", partialUpdate, err)
	}
	if _, ok := deepState.updates[disp]; ok {
		t.Fatal("depth-capped partial update must not poison the cache")
	}

	if _, err := toICategoryWithState(errDispatch(), newConversionState()); err == nil {
		t.Error("toICategoryWithState should fail on error dispatch")
	}
	if _, err := toIUpdateWithState(errDispatch(), newConversionState()); err == nil {
		t.Error("toIUpdateWithState should fail on error dispatch")
	}
	if _, err := toICategoriesWithState(errDispatch(), newConversionState()); err == nil {
		t.Error("toICategoriesWithState should fail on error dispatch")
	}
	if _, err := toIUpdatesWithState(errDispatch(), newConversionState()); err == nil {
		t.Error("toIUpdatesWithState should fail on error dispatch")
	}
}

func TestIWindowsDriverUpdate_OptionalFields_ErrorPaths(t *testing.T) {
	wdu := &IWindowsDriverUpdate{}
	populateDriverUpdateOptionalFields(wdu, errDispatch())
	if wdu.RebootRequired2 || wdu.IsPresent2 || wdu.BrowseOnly2 || wdu.AutoDownload2 != 0 || wdu.AutoSelection2 != 0 {
		t.Fatalf("optional driver fields must stay zero on failed reads: %+v", wdu)
	}
	u := &IUpdate{disp: errDispatch()}
	if got, err := u.ToWindowsDriverUpdate(); err != nil || got != nil {
		t.Fatalf("ToWindowsDriverUpdate on non-driver = %v, err = %v", got, err)
	}
}

func TestIWebProxy_NewAPIs_ErrorPaths(t *testing.T) {
	if _, err := toIWebProxy(errDispatch()); err == nil {
		t.Error("toIWebProxy should fail on error dispatch")
	}
	p := &IWebProxy{disp: errDispatch(), Address: "old", UserName: "old-user", BypassList: []string{"old"}}
	if err := p.PutAddress("new"); err == nil {
		t.Error("PutAddress should fail on error dispatch")
	}
	if p.Address != "old" {
		t.Error("failed put must not change Address")
	}
	if err := p.PutAutoDetect(true); err == nil {
		t.Error("PutAutoDetect should fail on error dispatch")
	}
	if p.AutoDetect {
		t.Error("failed put must not change AutoDetect")
	}
	if err := p.PutBypassProxyOnLocal(true); err == nil {
		t.Error("PutBypassProxyOnLocal should fail on error dispatch")
	}
	if p.BypassProxyOnLocal {
		t.Error("failed put must not change BypassProxyOnLocal")
	}
	if err := p.PutUserName("new-user"); err == nil {
		t.Error("PutUserName should fail on error dispatch")
	}
	if p.UserName != "old-user" {
		t.Error("failed put must not change UserName")
	}
	if err := p.PutBypassList([]string{"localhost"}); err == nil {
		t.Error("PutBypassList should fail when the string collection cannot be created")
	}
	if len(p.BypassList) != 1 || p.BypassList[0] != "old" {
		t.Error("failed put must not change BypassList")
	}
	if err := p.SetPassword("secret"); err == nil {
		t.Error("SetPassword should fail on error dispatch")
	}
	if err := p.PromptForCredentials(nil, "title"); err == nil {
		t.Error("PromptForCredentials(nil) should fail on error dispatch")
	}
	if err := p.PromptForCredentials(errDispatch(), "title"); err == nil {
		t.Error("PromptForCredentials should fail on error dispatch")
	}
	if err := p.PromptForCredentialsFromHwnd(12345, "title"); err == nil {
		t.Error("PromptForCredentialsFromHwnd should fail on error dispatch")
	}
}

func TestReadOnlyCollections_ErrorPaths(t *testing.T) {
	disp := errDispatch()

	if got, err := toICategoryCollection(nil); err != nil || got != nil {
		t.Fatalf("toICategoryCollection(nil) = %v, err = %v", got, err)
	}
	if _, err := toICategoryCollection(disp); err == nil {
		t.Error("toICategoryCollection should fail on error dispatch")
	}
	cc := &ICategoryCollection{disp: disp, Count: 2}
	if _, err := cc.Item(0); err == nil {
		t.Error("ICategoryCollection.Item should fail on error dispatch")
	}
	if _, err := cc.ToSlice(); err == nil {
		t.Error("ICategoryCollection.ToSlice should fail on error dispatch")
	}
	if _, err := cc.NewEnum(); err == nil {
		t.Error("ICategoryCollection.NewEnum should fail on error dispatch")
	}
	if cc.GetDispatch() != disp {
		t.Error("ICategoryCollection.GetDispatch must return the underlying dispatch")
	}

	if got, err := toIUpdateDownloadContentCollection(nil); err != nil || got != nil {
		t.Fatalf("toIUpdateDownloadContentCollection(nil) = %v, err = %v", got, err)
	}
	if _, err := toIUpdateDownloadContentCollection(disp); err == nil {
		t.Error("toIUpdateDownloadContentCollection should fail on error dispatch")
	}
	dcc := &IUpdateDownloadContentCollection{disp: disp, Count: 2}
	if _, err := dcc.Item(0); err == nil {
		t.Error("IUpdateDownloadContentCollection.Item should fail on error dispatch")
	}
	if _, err := dcc.ToSlice(); err == nil {
		t.Error("IUpdateDownloadContentCollection.ToSlice should fail on error dispatch")
	}
	if _, err := dcc.NewEnum(); err == nil {
		t.Error("IUpdateDownloadContentCollection.NewEnum should fail on error dispatch")
	}
	if dcc.GetDispatch() != disp {
		t.Error("IUpdateDownloadContentCollection.GetDispatch must return the underlying dispatch")
	}

	if got, err := toIUpdateExceptionCollection(nil); err != nil || got != nil {
		t.Fatalf("toIUpdateExceptionCollection(nil) = %v, err = %v", got, err)
	}
	if _, err := toIUpdateExceptionCollection(disp); err == nil {
		t.Error("toIUpdateExceptionCollection should fail on error dispatch")
	}
	ec := &IUpdateExceptionCollection{disp: disp, Count: 2}
	if _, err := ec.Item(0); err == nil {
		t.Error("IUpdateExceptionCollection.Item should fail on error dispatch")
	}
	if _, err := ec.ToSlice(); err == nil {
		t.Error("IUpdateExceptionCollection.ToSlice should fail on error dispatch")
	}
	if _, err := ec.NewEnum(); err == nil {
		t.Error("IUpdateExceptionCollection.NewEnum should fail on error dispatch")
	}
	if ec.GetDispatch() != disp {
		t.Error("IUpdateExceptionCollection.GetDispatch must return the underlying dispatch")
	}

	if got, err := toIUpdateHistoryEntryCollection(nil); err != nil || got != nil {
		t.Fatalf("toIUpdateHistoryEntryCollection(nil) = %v, err = %v", got, err)
	}
	if _, err := toIUpdateHistoryEntryCollection(disp); err == nil {
		t.Error("toIUpdateHistoryEntryCollection should fail on error dispatch")
	}
	hc := &IUpdateHistoryEntryCollection{disp: disp, Count: 2}
	if _, err := hc.Item(0); err == nil {
		t.Error("IUpdateHistoryEntryCollection.Item should fail on error dispatch")
	}
	if _, err := hc.ToSlice(); err == nil {
		t.Error("IUpdateHistoryEntryCollection.ToSlice should fail on error dispatch")
	}
	if _, err := hc.NewEnum(); err == nil {
		t.Error("IUpdateHistoryEntryCollection.NewEnum should fail on error dispatch")
	}
	if hc.GetDispatch() != disp {
		t.Error("IUpdateHistoryEntryCollection.GetDispatch must return the underlying dispatch")
	}

	if got, err := toIUpdateServiceCollection(nil); err != nil || got != nil {
		t.Fatalf("toIUpdateServiceCollection(nil) = %v, err = %v", got, err)
	}
	if _, err := toIUpdateServiceCollection(disp); err == nil {
		t.Error("toIUpdateServiceCollection should fail on error dispatch")
	}
	sc := &IUpdateServiceCollection{disp: disp, Count: 2}
	if _, err := sc.Item(0); err == nil {
		t.Error("IUpdateServiceCollection.Item should fail on error dispatch")
	}
	if _, err := sc.ToSlice(); err == nil {
		t.Error("IUpdateServiceCollection.ToSlice should fail on error dispatch")
	}
	if _, err := sc.NewEnum(); err == nil {
		t.Error("IUpdateServiceCollection.NewEnum should fail on error dispatch")
	}
	if sc.GetDispatch() != disp {
		t.Error("IUpdateServiceCollection.GetDispatch must return the underlying dispatch")
	}

	if got, err := toIWindowsDriverUpdateEntryCollection(nil); err != nil || got != nil {
		t.Fatalf("toIWindowsDriverUpdateEntryCollection(nil) = %v, err = %v", got, err)
	}
	if _, err := toIWindowsDriverUpdateEntryCollection(disp); err == nil {
		t.Error("toIWindowsDriverUpdateEntryCollection should fail on error dispatch")
	}
	dec := &IWindowsDriverUpdateEntryCollection{disp: disp, Count: 2}
	if _, err := dec.Item(0); err == nil {
		t.Error("IWindowsDriverUpdateEntryCollection.Item should fail on error dispatch")
	}
	if _, err := dec.ToSlice(); err == nil {
		t.Error("IWindowsDriverUpdateEntryCollection.ToSlice should fail on error dispatch")
	}
	if _, err := dec.NewEnum(); err == nil {
		t.Error("IWindowsDriverUpdateEntryCollection.NewEnum should fail on error dispatch")
	}
	if dec.GetDispatch() != disp {
		t.Error("IWindowsDriverUpdateEntryCollection.GetDispatch must return the underlying dispatch")
	}
}

func TestIUpdateEx_ErrorPaths(t *testing.T) {
	u := &IUpdate{disp: errDispatch()}
	ex := u.ToUpdateEx()
	if ex == nil || ex.IUpdate != u {
		t.Fatalf("ToUpdateEx must embed the original update: %+v", ex)
	}
	if _, err := ex.GetExtendedStaticProperty("IsLeaf"); err == nil {
		t.Error("GetExtendedStaticProperty should fail on error dispatch")
	}
	if _, err := ex.EvaluateExtendedDynamicProperty("IsApplicable"); err == nil {
		t.Error("EvaluateExtendedDynamicProperty should fail on error dispatch")
	}
}

func TestIInvalidProductLicenseException_ErrorPaths(t *testing.T) {
	e := &IUpdateException{disp: errDispatch()}
	if got, err := e.ToInvalidProductLicenseException(); err != nil || got != nil {
		t.Fatalf("ToInvalidProductLicenseException on plain exception = %v, err = %v", got, err)
	}
}

func TestCallbackArgs_ErrorPaths(t *testing.T) {
	if got, err := toIDownloadProgressChangedCallbackArgs(nil); err != nil || got != nil {
		t.Fatalf("toIDownloadProgressChangedCallbackArgs(nil) = %v, err = %v", got, err)
	}
	if _, err := toIDownloadProgressChangedCallbackArgs(errDispatch()); err == nil {
		t.Error("toIDownloadProgressChangedCallbackArgs should fail on error dispatch")
	}
	if got, err := toIInstallationProgressChangedCallbackArgs(nil); err != nil || got != nil {
		t.Fatalf("toIInstallationProgressChangedCallbackArgs(nil) = %v, err = %v", got, err)
	}
	if _, err := toIInstallationProgressChangedCallbackArgs(errDispatch()); err == nil {
		t.Error("toIInstallationProgressChangedCallbackArgs should fail on error dispatch")
	}
}

func TestIInstallationAgent_ErrorPaths(t *testing.T) {
	if _, err := NewInstallationAgent(); err == nil {
		t.Error("NewInstallationAgent should fail on non-windows platforms")
	}
	if got, err := toIInstallationAgent(nil); err != nil || got != nil {
		t.Fatalf("toIInstallationAgent(nil) = %v, err = %v", got, err)
	}
	agent := &IInstallationAgent{disp: errDispatch()}
	if err := agent.RecordInstallationResult("cookie", 0, nil); err == nil {
		t.Error("RecordInstallationResult should fail on error dispatch")
	}
	if err := agent.RecordInstallationResult("cookie", 0, &IStringCollection{disp: errDispatch()}); err == nil {
		t.Error("RecordInstallationResult with reporting data should fail on error dispatch")
	}
}

func TestIUpdateLockdown_ErrorPaths(t *testing.T) {
	if got, err := toIUpdateLockdown(nil); err != nil || got != nil {
		t.Fatalf("toIUpdateLockdown(nil) = %v, err = %v", got, err)
	}
	s := &IUpdateSession{disp: errDispatch()}
	if _, err := s.UpdateLockdown(); err == nil {
		t.Error("UpdateLockdown should fail on error dispatch")
	}
	l := &IUpdateLockdown{unknown: &ole.IUnknown{}}
	if err := l.LockDown(UpdateLockdownOptionUloForWebsiteAccess); err == nil {
		t.Error("LockDown should fail on non-windows platforms")
	}
}

// WUA returns LCID/ULONG properties (for example IUpdateSession.UserLocale)
// as VT_UI4, so the variant converters must handle every numeric VARIANT type
// instead of panicking on a single Go type.
func TestVariantNumericConverters(t *testing.T) {
	if got := variantToInt32(&ole.VARIANT{VT: ole.VT_UI4, Val: 1033}); got != 1033 {
		t.Errorf("variantToInt32(VT_UI4) = %d, want 1033", got)
	}
	if got := variantToInt32(&ole.VARIANT{VT: ole.VT_I4, Val: -1}); got != -1 {
		t.Errorf("variantToInt32(VT_I4) = %d, want -1", got)
	}
	if got := variantToInt32(&ole.VARIANT{VT: ole.VT_I8, Val: 7}); got != 7 {
		t.Errorf("variantToInt32(VT_I8) = %d, want 7", got)
	}
	if got := variantToInt64(&ole.VARIANT{VT: ole.VT_UI8, Val: 5}); got != 5 {
		t.Errorf("variantToInt64(VT_UI8) = %d, want 5", got)
	}
	if got := variantToInt64(&ole.VARIANT{VT: ole.VT_I4, Val: 42}); got != 42 {
		t.Errorf("variantToInt64(VT_I4) = %d, want 42", got)
	}
	if got := variantToInt64(&ole.VARIANT{VT: ole.VT_UI4, Val: 9}); got != 9 {
		t.Errorf("variantToInt64(VT_UI4) = %d, want 9", got)
	}
	if got := variantToFloat64(&ole.VARIANT{VT: ole.VT_R4, Val: int64(math.Float32bits(1.5))}); got != 1.5 {
		t.Errorf("variantToFloat64(VT_R4) = %v, want 1.5", got)
	}
	if got := variantToFloat32(&ole.VARIANT{VT: ole.VT_R8, Val: int64(math.Float64bits(2.5))}); got != 2.5 {
		t.Errorf("variantToFloat32(VT_R8) = %v, want 2.5", got)
	}
	if got := variantToString(&ole.VARIANT{VT: ole.VT_I4, Val: 1}); got != "" {
		t.Errorf("variantToString(VT_I4) = %q, want empty string", got)
	}
	if got := variantToBool(&ole.VARIANT{VT: ole.VT_I4, Val: 1}); got {
		t.Error("variantToBool(VT_I4) = true, want false")
	}
	if got := variantToTime(&ole.VARIANT{VT: ole.VT_I4, Val: 1}); got != nil {
		t.Errorf("variantToTime(VT_I4) = %v, want nil", got)
	}
}

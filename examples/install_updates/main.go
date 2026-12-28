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
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ceshihao/windowsupdate"
	"github.com/go-ole/go-ole"
	"github.com/scjalliance/comshim"
)

func main() {
	var (
		action       = flag.String("action", "list", "list, download, install, or uninstall")
		criteria     = flag.String("criteria", "", "WUA search criteria (defaults to available or installed updates)")
		client       = flag.String("client", "windowsupdate-go-install-example", "ClientApplicationID")
		selection    = flag.String("select", "", "One-based update indexes, e.g. 1,4,7 (empty selects all results)")
		asynchronous = flag.Bool("async", false, "Use BeginDownload/BeginInstall and poll job progress")
		acceptEula   = flag.Bool("accept-eula", false, "Accept EULAs before installing updates")
		forced       = flag.Bool("forced", false, "Force operations that may require a restart")
		quiet        = flag.Bool("quiet", false, "Request quiet installation where supported")
		priority     = flag.Int("priority", int(windowsupdate.DownloadPriorityDpHigh), "Download priority: 1=low, 2=normal, 3=high")
		limit        = flag.Int("limit", -1, "Maximum updates to display (-1 displays all)")
		showJSON     = flag.Bool("json", false, "Print machine-readable results")
		confirm      = flag.Bool("yes", false, "Confirm that download/install/uninstall is allowed")
	)
	flag.Parse()

	if err := run(*action, *criteria, *client, *selection, *asynchronous, *acceptEula, *forced, *quiet, int32(*priority), *limit, *showJSON, *confirm); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(action, criteria, client, selection string, asynchronous, acceptEula, forced, quiet bool, priority int32, limit int, showJSON, confirm bool) error {
	action = strings.ToLower(action)
	switch action {
	case "list", "download", "install", "uninstall":
	default:
		return fmt.Errorf("unknown action %q", action)
	}
	if criteria == "" {
		if action == "uninstall" {
			criteria = "IsInstalled=1"
		} else {
			criteria = "IsInstalled=0"
		}
	}

	comshim.Add(1)
	defer comshim.Done()

	ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED|ole.COINIT_SPEED_OVER_MEMORY)
	defer ole.CoUninitialize()

	session, err := windowsupdate.NewUpdateSession()
	if err != nil {
		return err
	}
	searcher, err := session.CreateUpdateSearcher()
	if err != nil {
		return err
	}
	if client != "" {
		if err := searcher.PutClientApplicationID(client); err != nil {
			return err
		}
	}

	fmt.Printf("Searching: %s\n", criteria)
	result, err := searcher.Search(criteria)
	if err != nil {
		return err
	}
	if result == nil {
		return fmt.Errorf("search returned no result")
	}
	if len(result.Updates) == 0 {
		fmt.Println("No updates matched the search criteria")
		return nil
	}

	selected, err := selectUpdates(result.Updates, selection, limit)
	if err != nil {
		return err
	}
	fmt.Printf("Selected %d update(s):\n", len(selected))
	for _, update := range selected {
		printUpdate(update)
	}
	if showJSON {
		if err := printJSON(summary(selected)); err != nil {
			return err
		}
	}

	if action == "list" {
		fmt.Println("\nUse -action download or -action install after reviewing the updates")
		return nil
	}
	if !confirm {
		return fmt.Errorf("%s can change the computer state; rerun with -yes (Administrator may be required)", action)
	}

	if action == "download" || action == "install" {
		downloadResult, err := downloadUpdates(session, selected, client, asynchronous, forced, quiet, priority)
		if err != nil {
			return err
		}
		printDownloadResult(downloadResult, selected, showJSON)
		if action == "download" {
			return nil
		}
		if downloadResult != nil && !operationCanContinue(downloadResult.ResultCode) {
			return fmt.Errorf("download did not complete successfully: %s", operationResultCode(downloadResult.ResultCode))
		}
	}

	if action == "install" {
		if err := acceptUpdateEulas(selected, acceptEula); err != nil {
			return err
		}
		installResult, err := installUpdates(session, selected, client, asynchronous, forced, quiet)
		if err != nil {
			return err
		}
		printInstallResult(installResult, selected, showJSON)
	}
	if action == "uninstall" {
		installResult, err := uninstallUpdates(session, selected, client, asynchronous, forced, quiet)
		if err != nil {
			return err
		}
		printInstallResult(installResult, selected, showJSON)
	}
	return nil
}

func selectUpdates(updates []*windowsupdate.IUpdate, selection string, limit int) ([]*windowsupdate.IUpdate, error) {
	if selection != "" {
		indexes, err := parseIndexes(selection, len(updates))
		if err != nil {
			return nil, err
		}
		selected := make([]*windowsupdate.IUpdate, 0, len(indexes))
		for _, index := range indexes {
			selected = append(selected, updates[index-1])
		}
		return selected, nil
	}
	if limit >= 0 && limit < len(updates) {
		return updates[:limit], nil
	}
	return updates, nil
}

func parseIndexes(value string, maximum int) ([]int, error) {
	seen := map[int]bool{}
	result := []int{}
	for _, field := range strings.Split(value, ",") {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		index, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("invalid update index %q: %w", field, err)
		}
		if index < 1 || index > maximum {
			return nil, fmt.Errorf("update index %d is outside 1..%d", index, maximum)
		}
		if !seen[index] {
			seen[index] = true
			result = append(result, index)
		}
	}
	sort.Ints(result)
	if len(result) == 0 {
		return nil, fmt.Errorf("no update indexes supplied")
	}
	return result, nil
}

func acceptUpdateEulas(updates []*windowsupdate.IUpdate, accept bool) error {
	for _, update := range updates {
		if update.EulaAccepted {
			continue
		}
		if !accept {
			return fmt.Errorf("EULA for %q has not been accepted; rerun with -accept-eula after reviewing it", update.Title)
		}
		if err := update.AcceptEula(); err != nil {
			return err
		}
	}
	return nil
}

func downloadUpdates(session *windowsupdate.IUpdateSession, updates []*windowsupdate.IUpdate, client string, asynchronous, forced, quiet bool, priority int32) (*windowsupdate.IDownloadResult, error) {
	downloader, err := session.CreateUpdateDownloader()
	if err != nil {
		return nil, err
	}
	if client != "" {
		if err := downloader.PutClientApplicationID(client); err != nil {
			return nil, err
		}
	}
	if err := downloader.PutIsForced(forced); err != nil {
		return nil, err
	}
	if err := downloader.PutPriority(priority); err != nil {
		return nil, err
	}
	if quiet {
		fmt.Println("warning: quiet is an installer setting; it is ignored by the downloader")
	}

	if !asynchronous {
		return downloader.Download(updates)
	}

	job, err := downloader.BeginDownload(updates)
	if err != nil {
		fmt.Fprintf(os.Stderr, "async download unavailable, falling back to sync: %v\n", err)
		return downloader.Download(updates)
	}
	if job == nil {
		return nil, fmt.Errorf("BeginDownload returned no job")
	}
	defer job.CleanUp()

	for {
		completed, err := job.GetIsCompleted()
		if err != nil {
			return nil, err
		}
		if progress, progressErr := job.GetProgress(); progressErr == nil && progress != nil {
			fmt.Printf("\rDownload progress: %3d%%", progress.PercentComplete)
		}
		if completed {
			fmt.Println()
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	return downloader.EndDownload(job)
}

func installUpdates(session *windowsupdate.IUpdateSession, updates []*windowsupdate.IUpdate, client string, asynchronous, forced, quiet bool) (*windowsupdate.IInstallationResult, error) {
	installer, err := session.CreateUpdateInstaller()
	if err != nil {
		return nil, err
	}
	if client != "" {
		if err := installer.PutClientApplicationID(client); err != nil {
			return nil, err
		}
	}
	if err := installer.PutIsForced(forced); err != nil {
		return nil, err
	}
	if err := installer.PutForceQuiet(quiet); err != nil {
		return nil, err
	}
	if err := installer.PutAllowSourcePrompts(!quiet); err != nil {
		return nil, err
	}

	if !asynchronous {
		return installer.Install(updates)
	}
	job, err := installer.BeginInstall(updates)
	if err != nil {
		fmt.Fprintf(os.Stderr, "async install unavailable, falling back to sync: %v\n", err)
		return installer.Install(updates)
	}
	if job == nil {
		return nil, fmt.Errorf("BeginInstall returned no job")
	}
	defer job.CleanUp()

	for {
		completed, err := job.GetIsCompleted()
		if err != nil {
			return nil, err
		}
		if progress, progressErr := job.GetProgress(); progressErr == nil && progress != nil {
			fmt.Printf("\rInstall progress: %3d%%", progress.PercentComplete)
		}
		if completed {
			fmt.Println()
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	return installer.EndInstall(job)
}

func uninstallUpdates(session *windowsupdate.IUpdateSession, updates []*windowsupdate.IUpdate, client string, asynchronous, forced, quiet bool) (*windowsupdate.IInstallationResult, error) {
	installer, err := session.CreateUpdateInstaller()
	if err != nil {
		return nil, err
	}
	if client != "" {
		if err := installer.PutClientApplicationID(client); err != nil {
			return nil, err
		}
	}
	if err := installer.PutIsForced(forced); err != nil {
		return nil, err
	}
	if err := installer.PutForceQuiet(quiet); err != nil {
		return nil, err
	}

	if !asynchronous {
		return installer.Uninstall(updates)
	}
	job, err := installer.BeginUninstall(updates)
	if err != nil {
		fmt.Fprintf(os.Stderr, "async uninstall unavailable, falling back to sync: %v\n", err)
		return installer.Uninstall(updates)
	}
	if job == nil {
		return nil, fmt.Errorf("BeginUninstall returned no job")
	}
	defer job.CleanUp()

	for {
		completed, err := job.GetIsCompleted()
		if err != nil {
			return nil, err
		}
		if progress, progressErr := job.GetProgress(); progressErr == nil && progress != nil {
			fmt.Printf("\rUninstall progress: %3d%%", progress.PercentComplete)
		}
		if completed {
			fmt.Println()
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	return installer.EndUninstall(job)
}

func printDownloadResult(result *windowsupdate.IDownloadResult, updates []*windowsupdate.IUpdate, showJSON bool) {
	if result == nil {
		fmt.Println("Download result: unavailable")
		return
	}
	fmt.Printf("Download result: %s, HResult=0x%x\n", operationResultCode(result.ResultCode), uint32(result.HResult))
	if showJSON {
		entries := make([]map[string]interface{}, 0, len(updates))
		for i, update := range updates {
			entry := map[string]interface{}{"title": update.Title, "index": i + 1}
			if updateResult, err := result.GetUpdateResult(int32(i)); err == nil && updateResult != nil {
				entry["resultCode"] = operationResultCode(updateResult.ResultCode)
				entry["hresult"] = fmt.Sprintf("0x%08x", uint32(updateResult.HResult))
			}
			entries = append(entries, entry)
		}
		_ = printJSON(map[string]interface{}{
			"operation": "download",
			"result":    operationResultCode(result.ResultCode),
			"hresult":   fmt.Sprintf("0x%08x", uint32(result.HResult)),
			"updates":   entries,
		})
		return
	}
	for i, update := range updates {
		updateResult, err := result.GetUpdateResult(int32(i))
		if err != nil {
			fmt.Printf("  update %d: cannot read result: %v\n", i+1, err)
			continue
		}
		fmt.Printf("  update %d: %s: %s\n", i+1, truncate(update.Title, 60), operationResultCode(updateResult.ResultCode))
	}
}

func printInstallResult(result *windowsupdate.IInstallationResult, updates []*windowsupdate.IUpdate, showJSON bool) {
	if result == nil {
		fmt.Println("Installation result: unavailable")
		return
	}
	fmt.Printf("Installation result: %s, HResult=0x%x, reboot required=%v\n",
		operationResultCode(result.ResultCode), uint32(result.HResult), result.RebootRequired)
	if showJSON {
		entries := make([]map[string]interface{}, 0, len(updates))
		for i, update := range updates {
			entry := map[string]interface{}{"title": update.Title, "index": i + 1}
			if updateResult, err := result.GetUpdateResult(int32(i)); err == nil && updateResult != nil {
				entry["resultCode"] = operationResultCode(updateResult.ResultCode)
				entry["hresult"] = fmt.Sprintf("0x%08x", uint32(updateResult.HResult))
				entry["rebootRequired"] = updateResult.RebootRequired
			}
			entries = append(entries, entry)
		}
		_ = printJSON(map[string]interface{}{
			"operation":      "installation",
			"result":         operationResultCode(result.ResultCode),
			"hresult":        fmt.Sprintf("0x%08x", uint32(result.HResult)),
			"rebootRequired": result.RebootRequired,
			"updates":        entries,
		})
		return
	}
	for i, update := range updates {
		updateResult, err := result.GetUpdateResult(int32(i))
		if err != nil {
			fmt.Printf("  update %d: cannot read result: %v\n", i+1, err)
			continue
		}
		fmt.Printf("  update %d: %s: %s\n", i+1, truncate(update.Title, 60), operationResultCode(updateResult.ResultCode))
	}
}

func printUpdate(update *windowsupdate.IUpdate) {
	identity := ""
	if update.Identity != nil {
		identity = fmt.Sprintf("%s/%d", update.Identity.UpdateID, update.Identity.RevisionNumber)
	}
	fmt.Printf("  %s\n", truncate(update.Title, 74))
	fmt.Printf("    KB=%v size=%.1f MB downloaded=%v installed=%v eula=%v identity=%s\n",
		update.KBArticleIDs, float64(update.MaxDownloadSize)/1024/1024, update.IsDownloaded,
		update.IsInstalled, update.EulaAccepted, identity)
}

func summary(updates []*windowsupdate.IUpdate) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(updates))
	for _, update := range updates {
		item := map[string]interface{}{
			"title":            update.Title,
			"kbArticleIDs":     update.KBArticleIDs,
			"deploymentAction": deploymentAction(update.DeploymentAction),
			"downloadPriority": priorityName(update.DownloadPriority),
			"minSize":          update.MinDownloadSize,
			"maxSize":          update.MaxDownloadSize,
			"isDownloaded":     update.IsDownloaded,
			"isInstalled":      update.IsInstalled,
			"eulaAccepted":     update.EulaAccepted,
			"rebootRequired":   update.RebootRequired,
		}
		if update.Identity != nil {
			item["updateId"] = update.Identity.UpdateID
			item["revisionNumber"] = update.Identity.RevisionNumber
		}
		result = append(result, item)
	}
	return result
}

func operationCanContinue(value int32) bool {
	return value == windowsupdate.OperationResultCodeOrcSucceeded || value == windowsupdate.OperationResultCodeOrcSucceededWithErrors
}

func printJSON(value interface{}) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func deploymentAction(value int32) string {
	switch value {
	case windowsupdate.DeploymentActionDaNone:
		return "none"
	case windowsupdate.DeploymentActionDaDetection:
		return "detection"
	case windowsupdate.DeploymentActionDaInstallation:
		return "installation"
	case windowsupdate.DeploymentActionDaUninstallation:
		return "uninstallation"
	case windowsupdate.DeploymentActionDaOptionalInstallation:
		return "optional installation"
	default:
		return fmt.Sprintf("unknown (%d)", value)
	}
}

func priorityName(value int32) string {
	switch value {
	case windowsupdate.DownloadPriorityDpLow:
		return "low"
	case windowsupdate.DownloadPriorityDpNormal:
		return "normal"
	case windowsupdate.DownloadPriorityDpHigh:
		return "high"
	default:
		return fmt.Sprintf("unknown (%d)", value)
	}
}

func operationResultCode(value int32) string {
	switch value {
	case windowsupdate.OperationResultCodeOrcNotStarted:
		return "not started"
	case windowsupdate.OperationResultCodeOrcInProgress:
		return "in progress"
	case windowsupdate.OperationResultCodeOrcSucceeded:
		return "succeeded"
	case windowsupdate.OperationResultCodeOrcSucceededWithErrors:
		return "succeeded with errors"
	case windowsupdate.OperationResultCodeOrcFailed:
		return "failed"
	case windowsupdate.OperationResultCodeOrcAborted:
		return "aborted"
	default:
		return fmt.Sprintf("unknown (%d)", value)
	}
}

func truncate(value string, width int) string {
	runes := []rune(value)
	if len(runes) <= width {
		return value
	}
	return string(runes[:width]) + "..."
}

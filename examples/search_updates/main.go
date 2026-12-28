/*
Copyright 2022 Zheng Dayu
Licensed under the Apache License, Version 2.0 (the License);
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
	"time"

	"github.com/ceshihao/windowsupdate"
	"github.com/go-ole/go-ole"
)

func main() {
	var (
		criteria     = flag.String("criteria", "IsInstalled=0", "WUA search criteria")
		client       = flag.String("client", "windowsupdate-go-search-example", "ClientApplicationID")
		server       = flag.Int("server", int(windowsupdate.ServerSelectionSsDefault), "ServerSelection: 0=default, 1=managed, 2=Windows Update, 3=other")
		serviceID    = flag.String("service-id", "", "Service ID to search (sets server selection to managed server)")
		online       = flag.Bool("online", true, "Whether the searcher is allowed to search online")
		asynchronous = flag.Bool("async", false, "Use BeginSearch/EndSearch and poll the search job")
		limit        = flag.Int("limit", -1, "Maximum updates to print (-1 prints all)")
		showJSON     = flag.Bool("json", false, "Print the search result as indented JSON")
	)
	flag.Parse()

	if err := runSearch(*criteria, *client, int32(*server), *serviceID, *online, *asynchronous, *limit, *showJSON); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func runSearch(criteria, client string, server int32, serviceID string, online, asynchronous bool, limit int, showJSON bool) error {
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
			return fmt.Errorf("set client application ID: %w", err)
		}
	}
	if serviceID != "" {
		if err := searcher.PutServiceID(serviceID); err != nil {
			return fmt.Errorf("set service ID: %w", err)
		}
		server = windowsupdate.ServerSelectionSsManagedServer
	}
	if err := searcher.PutServerSelection(server); err != nil {
		return fmt.Errorf("set server selection: %w", err)
	}
	if err := searcher.PutOnline(online); err != nil {
		return fmt.Errorf("set online: %w", err)
	}

	result, err := searchUpdates(searcher, criteria, asynchronous)
	if err != nil {
		return err
	}

	fmt.Printf("Search result: %s, updates=%d, warnings=%d, root categories=%d\n",
		operationResultCode(result.ResultCode), len(result.Updates), len(result.Warnings), len(result.RootCategories))

	if showJSON {
		return printJSON(result)
	}

	for i, category := range result.RootCategories {
		fmt.Printf("Category %d: %s (ID=%s, children=%d)\n", i+1, category.Name, category.CategoryID, len(category.Children))
	}
	for _, warning := range result.Warnings {
		fmt.Printf("Warning: context=%d, HResult=0x%x, message=%s\n", warning.Context, uint32(warning.HResult), warning.Message)
	}
	for i, update := range result.Updates {
		if limit >= 0 && i >= limit {
			fmt.Printf("... %d more updates omitted\n", len(result.Updates)-i)
			break
		}
		printUpdate(update, i+1)
	}
	return nil
}

func searchUpdates(searcher *windowsupdate.IUpdateSearcher, criteria string, asynchronous bool) (*windowsupdate.ISearchResult, error) {
	if !asynchronous {
		return searcher.Search(criteria)
	}

	job, err := searcher.BeginSearch(criteria)
	if err != nil {
		fmt.Fprintf(os.Stderr, "async search unavailable, falling back to sync: %v\n", err)
		return searcher.Search(criteria)
	}
	if job == nil {
		return searcher.Search(criteria)
	}
	defer job.CleanUp()

	for {
		completed, err := job.GetIsCompleted()
		if err != nil {
			return nil, err
		}
		if completed {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	return searcher.EndSearch(job)
}

func printUpdate(update *windowsupdate.IUpdate, index int) {
	identity := "<unknown>"
	if update.Identity != nil {
		identity = fmt.Sprintf("%s/%d", update.Identity.UpdateID, update.Identity.RevisionNumber)
	}
	fmt.Printf("[%2d] %s\n", index, truncate(update.Title, 74))
	fmt.Printf("     action=%s KB=%v size=%.1f MB downloaded=%v installed=%v reboot=%v identity=%s\n",
		deploymentAction(update.DeploymentAction), update.KBArticleIDs, float64(update.MaxDownloadSize)/1024/1024,
		update.IsDownloaded, update.IsInstalled, update.RebootRequired, identity)
}

func printJSON(value interface{}) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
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

func truncate(value string, width int) string {
	runes := []rune(value)
	if len(runes) <= width {
		return value
	}
	return string(runes[:width]) + "..."
}

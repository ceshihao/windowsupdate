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
	"github.com/scjalliance/comshim"
)

func main() {
	var (
		client   = flag.String("client", "windowsupdate-go-history-example", "ClientApplicationID")
		start    = flag.Int("start", 0, "Zero-based start index")
		count    = flag.Int("count", -1, "Entries to read (-1 reads all entries)")
		limit    = flag.Int("limit", -1, "Maximum table rows to print (-1 prints all)")
		showAll  = flag.Bool("full", false, "Include installation/uninstallation details in JSON output")
		showJSON = flag.Bool("json", false, "Print update history as indented JSON")
	)
	flag.Parse()

	if err := runHistory(*client, int32(*start), int32(*count), *limit, *showAll, *showJSON); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func runHistory(client string, start, count int32, limit int, showAll, showJSON bool) error {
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

	total, err := searcher.GetTotalHistoryCount()
	if err != nil {
		return err
	}
	if start < 0 || start > total {
		return fmt.Errorf("start index %d is outside history range 0..%d", start, total)
	}
	if count < 0 {
		count = total - start
	}
	if start+count > total {
		count = total - start
	}

	history, err := searcher.QueryHistory(start, count)
	if err != nil {
		return err
	}

	fmt.Printf("Total history entries: %d, returned: %d\n", total, len(history))
	if showJSON {
		return printJSON(historyEntries(history, showAll))
	}
	for i, entry := range history {
		if limit >= 0 && i >= limit {
			fmt.Printf("... %d more entries omitted\n", len(history)-i)
			break
		}
		date := "<unknown>"
		if entry.Date != nil {
			date = entry.Date.Format("2006-01-02 15:04:05")
		}
		fmt.Printf("[%2d] %s %s: %s\n", i+1, date, updateOperation(entry.Operation), entry.Title)
		fmt.Printf("     result=%s hresult=0x%x service=%s\n",
			operationResultCode(entry.ResultCode), uint32(entry.HResult), entry.ServiceID)
		if showAll {
			fmt.Printf("     description=%s\n", entry.Description)
			fmt.Printf("     uninstallation steps=%v notes=%s support=%s\n",
				entry.UninstallationSteps, entry.UninstallationNotes, entry.SupportUrl)
		}
	}
	return nil
}

type historySummary struct {
	Title       string `json:"title"`
	Date        string `json:"date,omitempty"`
	Operation   string `json:"operation"`
	ResultCode  string `json:"resultCode"`
	HResult     string `json:"hresult"`
	ServiceID   string `json:"serviceId,omitempty"`
	Description string `json:"description,omitempty"`
	SupportURL  string `json:"supportUrl,omitempty"`
	UpdateID    string `json:"updateId,omitempty"`
	Revision    int32  `json:"revisionNumber,omitempty"`
}

func historyEntries(entries []*windowsupdate.IUpdateHistoryEntry, full bool) []historySummary {
	result := make([]historySummary, 0, len(entries))
	for _, entry := range entries {
		date := ""
		if entry.Date != nil {
			date = entry.Date.Format("2006-01-02T15:04:05Z07:00")
		}
		summary := historySummary{
			Title:      entry.Title,
			Date:       date,
			Operation:  updateOperation(entry.Operation),
			ResultCode: operationResultCode(entry.ResultCode),
			HResult:    fmt.Sprintf("0x%08x", uint32(entry.HResult)),
			ServiceID:  entry.ServiceID,
		}
		if full {
			summary.Description = entry.Description
			summary.SupportURL = entry.SupportUrl
			if entry.UpdateIdentity != nil {
				summary.UpdateID = entry.UpdateIdentity.UpdateID
				summary.Revision = entry.UpdateIdentity.RevisionNumber
			}
		}
		result = append(result, summary)
	}
	return result
}

func printJSON(value interface{}) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func updateOperation(value int32) string {
	switch value {
	case windowsupdate.UpdateOperationUoInstallation:
		return "installation"
	case windowsupdate.UpdateOperationUoUninstallation:
		return "uninstallation"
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

# WindowsUpdate

[![Windows Go Test](https://github.com/ceshihao/windowsupdate/actions/workflows/windows-test.yml/badge.svg?branch=master)](https://github.com/ceshihao/windowsupdate/actions/workflows/windows-test.yml?query=branch%3Amaster)
[![codecov](https://codecov.io/gh/ceshihao/windowsupdate/branch/master/graph/badge.svg)](https://codecov.io/gh/ceshihao/windowsupdate)

A Go binding for the [Windows Update Agent (WUA) API](https://docs.microsoft.com/en-us/windows/win32/wua_sdk/portal-client), built on [go-ole](https://github.com/go-ole/go-ole).

This package exposes common WUA COM types as Go structs, including updates, searchers, installers, downloaders, sessions, service managers, automatic-update settings, history entries, categories, and driver updates.

## Supported operations

The binding currently provides access to these WUA areas:

- **Update sessions**: create searchers, installers, and downloaders.
- **Update search**: synchronous and asynchronous searches, server selection, service IDs, and criteria strings.
- **Download and install**: synchronous and asynchronous downloads, installations, and uninstallations, with progress polling.
- **Update history**: query all history or a page of history and inspect operation, result, date, and identity.
- **Update metadata**: title, KB articles, severity, description, size, download contents, EULA status, installation behavior, categories, and identity.
- **Automatic Updates**: inspect settings and conditionally pause, resume, detect updates, or save settings.
- **Update services**: list services registered with Windows Update and change registrations explicitly.
- **Agent and system information**: query WUA version and reboot-required status.

## Requirements

- Windows with the Windows Update Agent COM API available.
- Go 1.24 or newer.
- Administrator privileges are normally required for downloading or installing updates, changing Automatic Updates settings, or registering services.
- COM must be initialized on the calling thread. The examples initialize COM in single-threaded apartment mode:

```go
ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED|ole.COINIT_SPEED_OVER_MEMORY)
defer ole.CoUninitialize()
```

## Installation

```sh
go get github.com/ceshihao/windowsupdate
```

Examples are separate Go modules that use a local `replace` rule, so each can be built independently from its own directory:

```sh
cd examples/search_updates
go build .
```

## Quickstart

### Search available updates

```go
package main

import (
	"fmt"
	"os"

	"github.com/ceshihao/windowsupdate"
	"github.com/go-ole/go-ole"
)

func main() {
	ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED|ole.COINIT_SPEED_OVER_MEMORY)
	defer ole.CoUninitialize()

	session, err := windowsupdate.NewUpdateSession()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	searcher, err := session.CreateUpdateSearcher()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := searcher.PutClientApplicationID("example-client"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	result, err := searcher.Search("IsInstalled=0")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, update := range result.Updates {
		fmt.Printf("%s / KB=%v\n", update.Title, update.KBArticleIDs)
	}
}
```

### Query update history

```go
session, err := windowsupdate.NewUpdateSession()
if err != nil {
	return err
}

searcher, err := session.CreateUpdateSearcher()
if err != nil {
	return err
}

total, err := searcher.GetTotalHistoryCount()
if err != nil {
	return err
}

history, err := searcher.QueryHistory(0, total)
if err != nil {
	return err
}

for _, entry := range history {
	fmt.Printf("%s: %s\n", entry.Title, entry.ServiceID)
}
```

### Download and install selected updates

The binding requires updates to be placed in an `IUpdateCollection` through the downloader or installer before calling a deployment method. The high-level methods accept `[]*IUpdate` and build that collection for you.

```go
downloader, err := session.CreateUpdateDownloader()
if err != nil {
	return err
}
if err := downloader.PutPriority(windowsupdate.DownloadPriorityDpHigh); err != nil {
	return err
}

downloadResult, err := downloader.Download(updates)
if err != nil {
	return err
}

installer, err := session.CreateUpdateInstaller()
if err != nil {
	return err
}
if err := installer.PutForceQuiet(true); err != nil {
	return err
}

installResult, err := installer.Install(updates)
if err != nil {
	return err
}

fmt.Printf("install result=%d hresult=0x%x reboot=%v\n",
	installResult.ResultCode, uint32(installResult.HResult), installResult.RebootRequired)
```

## Examples

The `examples` directory contains standalone programs. All examples are Windows programs because they call COM objects provided by Windows Update Agent.

| Example | Purpose | Default behavior | Mutates the system? |
|---|---|---|---|
| [`search_updates`](./examples/search_updates) | Search updates and inspect results, categories, warnings, and metadata. | Read-only search with `IsInstalled=0`. | No |
| [`query_update_history`](./examples/query_update_history) | Read update-history count and entries, with table or JSON output. | Read-only history query. | No |
| [`install_updates`](./examples/install_updates) | Search, select, download, install, or uninstall updates with progress polling. | Lists candidates first. | Only with `-action download`, `-action install`, or `-action uninstall` plus `-yes` |
| [`automatic_updates`](./examples/automatic_updates) | Inspect and optionally change Automatic Updates settings. | Prints current settings. | Only with action flags plus `-yes` |
| [`update_services`](./examples/update_services) | List update services and optionally register, remove, or enroll services. | Prints registered services. | Only with service flags plus `-yes` |
| [`agent_info`](./examples/agent_info) | Query WUA version and system reboot status. | Read-only information. | No |

### Search updates

```sh
cd examples/search_updates
go run .
go run . -criteria "IsInstalled=0 AND DeploymentAction=Installation"
go run . -async -json
```

Useful flags:

```text
-criteria string        WUA search criteria
-online                 Allow online searching
-server                 0=default, 1=managed, 2=Windows Update, 3=other
-service-id             Search a specific registered update service
-async                  Use BeginSearch/EndSearch
-json                   Print the result as JSON
-limit                  Limit table output
```

### Query update history

```sh
cd examples/query_update_history
go run .
go run . -start 0 -count 20
go run . -json -full
```

Useful flags:

```text
-start    Zero-based history start index
-count    Number of entries to read; -1 reads all entries from start
-limit    Maximum table rows to print
-json     Print JSON output
-full     Include more history fields in JSON output
```

### Download and install updates

Review candidates first:

```sh
cd examples/install_updates
go run . -action list
go run . -action list -criteria "IsInstalled=0 AND IsHidden=0"
```

Download or install selected updates deliberately:

```sh
go run . -action download -select 1,3 -yes
go run . -action install -select 1,3 -accept-eula -yes
go run . -action install -async -yes
```

Important flags:

```text
-action         list, download, install, or uninstall
-criteria       WUA search criteria
-select         Comma-separated one-based indexes from the displayed result list
-async          Use BeginDownload/BeginInstall and poll progress
-accept-eula    Accept EULAs before installation
-forced         Request forced operation where supported
-quiet          Request quiet installation and disable source prompts
-priority       Download priority
-yes            Explicit confirmation required for system-changing actions
```

### Automatic Updates settings

Print settings:

```sh
cd examples/automatic_updates
go run .
```

Change settings only after review. This normally requires Administrator:

```sh
go run . -notification-level 3 -save -yes
go run . -detect -yes
```

The sample supports `-notification-level`, `-day`, `-hour`, `-refresh`, `-save`, `-detect`, `-pause`, `-resume`, `-show-dialog`, and `-yes`.

### Update service manager

List services registered with Windows Update:

```sh
cd examples/update_services
go run .
```

Service registration changes require explicit confirmation:

```sh
go run . -add-service "{service-guid}" -authorization-cab "C:\path\auth.cab" -yes
go run . -register-au "{service-guid}" -yes
go run . -unregister-au "{service-guid}" -yes
go run . -remove-service "{service-guid}" -yes
```

### Agent and system information

```sh
cd examples/agent_info
go run .
go run . -json
```

## Asynchronous pattern

The asynchronous methods follow the COM `BeginXxx`/`EndXxx` pattern. This package passes a shared no-op callback object to satisfy WUA's non-NULL callback requirement. Completion can then be polled through the job object:

```go
job, err := downloader.BeginDownload(updates)
if err != nil {
	return err
}
defer job.CleanUp()

for {
	completed, err := job.GetIsCompleted()
	if err != nil {
		return err
	}

	progress, err := job.GetProgress()
	if err == nil {
		fmt.Printf("download: %d%%\n", progress.PercentComplete)
	}

	if completed {
		break
	}
	time.Sleep(500 * time.Millisecond)
}

result, err := downloader.EndDownload(job)
if err != nil {
	return err
}
```

The same pattern is available for `IUpdateInstaller.BeginInstall`, `EndInstall`, `BeginUninstall`, and `EndUninstall`. For searches, use `IUpdateSearcher.BeginSearch`, poll `ISearchJob.GetIsCompleted`, then call `EndSearch`.

## API map

| Task | Entry point |
|---|---|
| Start working with updates | `NewUpdateSession()` |
| Search installed/available updates | `session.CreateUpdateSearcher()` then `Search()` or `BeginSearch()`/`EndSearch()` |
| Inspect history | `searcher.GetTotalHistoryCount()` and `QueryHistory()` |
| Download updates | `session.CreateUpdateDownloader()` then `Download()`, `Download2()`, or `BeginDownload()`/`EndDownload()` |
| Install or uninstall updates | `session.CreateUpdateInstaller()` then `Install()`, `Uninstall()`, `RunWizard()`, or async methods |
| Inspect a driver update | `update.ToWindowsDriverUpdate()` |
| Read extended update properties | `update.ToUpdateEx()` then `GetExtendedStaticProperty()`/`EvaluateExtendedDynamicProperty()` |
| Configure a web proxy | `session.WebProxy` then `PutAddress()`, `PutBypassList()`, `SetPassword()`, or `session.PutWebProxy()` |
| List and register services | `NewUpdateServiceManager()` then `AddService2()`/`QueryServiceRegistration()` |
| Inspect Automatic Updates | `NewAutomaticUpdates()` then `GetSettings()`/`GetResults()` |
| Record an external installation result | `NewInstallationAgent()` then `RecordInstallationResult()` |
| Lock down a session for website use | `session.UpdateLockdown()` then `LockDown()` |
| Query WUA version | `NewWindowsUpdateAgentInfo()` |
| Check reboot status | `NewSystemInformation()` |

## Notes and limitations

- WUA is a Windows COM API. The package compiles on other platforms for CI and code navigation, but functional calls require Windows.
- Newer interface versions are represented by adding fields and methods to the corresponding Go struct. Optional properties introduced by interfaces such as `IUpdate2` through `IUpdate5`, `IUpdateSearcher2`/`IUpdateSearcher3`, or `IWindowsDriverUpdate2` through `IWindowsDriverUpdate5` may remain zero-valued when unavailable on an older agent.
- The asynchronous callbacks in this package are intentionally no-op adapters. Use the job polling pattern for progress and completion unless you build a custom callback implementation.
- Installer parent windows are supported through `PutParentHwnd()` (window handle) and `PutParentWindow()` (`IUnknown`); both are Windows-specific values.
- Installations can reboot the machine depending on update behavior and flags. Review results before enabling forced or quiet automation.

## Development

Run package tests:

```sh
go test ./...
```

Build all example modules from a Windows machine or a Windows CI job:

```sh
for example in examples/*/; do
  if [ -f "$example/go.mod" ]; then
    (cd "$example" && go build .)
  fi
done
```

Check formatting and vet:

```sh
gofmt -l .
go vet -unsafeptr=false ./...
```

Windows CI runs the package tests and example builds in [`.github/workflows/windows-test.yml`](./.github/workflows/windows-test.yml).

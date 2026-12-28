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
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ceshihao/windowsupdate"
	"github.com/go-ole/go-ole"
)

func main() {
	var (
		level      = flag.Int("notification-level", -1, "Set Automatic Updates notification level (0-4)")
		day        = flag.Int("day", -1, "Set scheduled installation day (0-7; ignored on Windows 8+)")
		hour       = flag.Int("hour", -1, "Set scheduled installation hour (0-23; ignored on Windows 8+)")
		refresh    = flag.Bool("refresh", false, "Call Refresh and re-read settings")
		save       = flag.Bool("save", false, "Call Save after changing settings")
		detectNow  = flag.Bool("detect", false, "Start an Automatic Updates detection cycle")
		pause      = flag.Bool("pause", false, "Pause Automatic Updates")
		resume     = flag.Bool("resume", false, "Resume Automatic Updates")
		showDialog = flag.Bool("show-dialog", false, "Open the Automatic Updates settings dialog")
		confirm    = flag.Bool("yes", false, "Confirm that system settings may be changed")
	)
	flag.Parse()

	if err := runAutomaticUpdates(*level, *day, *hour, *refresh, *save, *detectNow, *pause, *resume, *showDialog, *confirm); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func runAutomaticUpdates(level, day, hour int, refresh, save, detectNow, pause, resume, showDialog, confirm bool) error {
	ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED|ole.COINIT_SPEED_OVER_MEMORY)
	defer ole.CoUninitialize()

	automaticUpdates, err := windowsupdate.NewAutomaticUpdates()
	if err != nil {
		return err
	}

	settings, err := automaticUpdates.GetSettings()
	if err != nil {
		return err
	}
	if refresh {
		if err := settings.Refresh(); err != nil {
			return err
		}
	}
	printSettings(automaticUpdates, settings)

	changing := level >= 0 || day >= 0 || hour >= 0 || save || detectNow || pause || resume || showDialog
	if !changing {
		return nil
	}
	if !confirm {
		return fmt.Errorf("this command can change system settings; rerun with -yes (Administrator may be required)")
	}

	if level >= 0 {
		if err := settings.PutNotificationLevel(int32(level)); err != nil {
			return err
		}
	}
	if day >= 0 {
		if err := settings.PutScheduledInstallationDay(int32(day)); err != nil {
			return err
		}
	}
	if hour >= 0 {
		if err := settings.PutScheduledInstallationTime(int32(hour)); err != nil {
			return err
		}
	}
	if save {
		if err := settings.Save(); err != nil {
			return err
		}
		fmt.Println("settings saved")
	}
	if pause {
		if err := automaticUpdates.Pause(); err != nil {
			return err
		}
		fmt.Println("Automatic Updates paused")
	}
	if resume {
		if err := automaticUpdates.Resume(); err != nil {
			return err
		}
		fmt.Println("Automatic Updates resumed")
	}
	if detectNow {
		if err := automaticUpdates.DetectNow(); err != nil {
			return err
		}
		fmt.Println("detection started")
	}
	if showDialog {
		if err := automaticUpdates.ShowSettingsDialog(); err != nil {
			return err
		}
		fmt.Println("settings dialog closed")
	}

	printSettings(automaticUpdates, settings)
	results, err := automaticUpdates.GetResults()
	if err == nil {
		printResults(results)
	}
	return nil
}

func printSettings(automaticUpdates *windowsupdate.IAutomaticUpdates, settings *windowsupdate.IAutomaticUpdatesSettings) {
	fmt.Printf("Service enabled: %v\n", automaticUpdates.ServiceEnabled)
	fmt.Printf("Notification level: %s\n", notificationLevel(settings.NotificationLevel))
	fmt.Printf("Read only: %v, required: %v\n", settings.ReadOnly, settings.Required)
	fmt.Printf("Scheduled day: %s, scheduled hour: %d\n", scheduledInstallationDay(settings.ScheduledInstallationDay), settings.ScheduledInstallationTime)
}

func printResults(results *windowsupdate.IAutomaticUpdatesResults) {
	fmt.Printf("Last search success: %s\n", formatTime(results.LastSearchSuccessDate))
	fmt.Printf("Last installation success: %s\n", formatTime(results.LastInstallationSuccessDate))
}

func notificationLevel(value int32) string {
	switch value {
	case windowsupdate.AutomaticUpdatesNotificationLevelAunlNotConfigured:
		return "not configured"
	case windowsupdate.AutomaticUpdatesNotificationLevelAunlDisabled:
		return "disabled"
	case windowsupdate.AutomaticUpdatesNotificationLevelAunlNotifyBeforeDownload:
		return "notify before download"
	case windowsupdate.AutomaticUpdatesNotificationLevelAunlNotifyBeforeInstallation:
		return "notify before installation"
	case windowsupdate.AutomaticUpdatesNotificationLevelAunlScheduledInstallation:
		return "scheduled installation"
	default:
		return fmt.Sprintf("unknown (%d)", value)
	}
}

func scheduledInstallationDay(value int32) string {
	days := []string{"every day", "Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	if value >= 0 && int(value) < len(days) {
		return days[value]
	}
	return fmt.Sprintf("unknown (%d)", value)
}

func formatTime(value *time.Time) string {
	if value == nil {
		return "not recorded"
	}
	return value.Format(time.RFC3339)
}

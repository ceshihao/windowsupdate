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
	"flag"
	"fmt"
	"os"

	"github.com/ceshihao/windowsupdate"
	"github.com/go-ole/go-ole"
)

func main() {
	var (
		addService       = flag.String("add-service", "", "Service GUID to register")
		authorizationCab = flag.String("authorization-cab", "", "Authorization .cab path required by -add-service")
		registerWithAU   = flag.String("register-au", "", "Registered service GUID to enroll with Automatic Updates")
		unregisterFromAU = flag.String("unregister-au", "", "Registered service GUID to remove from Automatic Updates")
		removeService    = flag.String("remove-service", "", "Service GUID to unregister")
		client           = flag.String("client", "windowsupdate-go-service-example", "ClientApplicationID")
		confirm          = flag.Bool("yes", false, "Confirm that update-service registrations may be changed")
		limit            = flag.Int("limit", -1, "Maximum services to print (-1 prints all)")
	)
	flag.Parse()

	if err := runServiceManager(*addService, *authorizationCab, *registerWithAU, *unregisterFromAU, *removeService, *client, *confirm, *limit); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func runServiceManager(addService, authorizationCab, registerWithAU, unregisterFromAU, removeService, client string, confirm bool, limit int) error {
	ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED|ole.COINIT_SPEED_OVER_MEMORY)
	defer ole.CoUninitialize()

	manager, err := windowsupdate.NewUpdateServiceManager()
	if err != nil {
		return err
	}
	if client != "" {
		if err := manager.PutClientApplicationID(client); err != nil {
			return fmt.Errorf("set client application ID: %w", err)
		}
	}

	printServices(manager.Services, limit)

	mutating := addService != "" || registerWithAU != "" || unregisterFromAU != "" || removeService != ""
	if !mutating {
		return nil
	}
	if !confirm {
		return fmt.Errorf("service registration changes require -yes (Administrator is normally required)")
	}
	if addService != "" {
		if authorizationCab == "" {
			return fmt.Errorf("-add-service requires -authorization-cab")
		}
		service, err := manager.AddService(addService, authorizationCab)
		if err != nil {
			return err
		}
		fmt.Printf("registered service: %s\n", service.Name)
	}
	if registerWithAU != "" {
		if err := manager.RegisterServiceWithAU(registerWithAU); err != nil {
			return err
		}
		fmt.Printf("registered %s with Automatic Updates\n", registerWithAU)
	}
	if unregisterFromAU != "" {
		if err := manager.UnregisterServiceWithAU(unregisterFromAU); err != nil {
			return err
		}
		fmt.Printf("unregistered %s from Automatic Updates\n", unregisterFromAU)
	}
	if removeService != "" {
		if err := manager.RemoveService(removeService); err != nil {
			return err
		}
		fmt.Printf("removed service %s\n", removeService)
	}
	return nil
}

func printServices(services []*windowsupdate.IUpdateService, limit int) {
	fmt.Printf("Registered services: %d\n", len(services))
	for i, service := range services {
		if limit >= 0 && i >= limit {
			fmt.Printf("... %d more services omitted\n", len(services)-i)
			return
		}
		fmt.Printf("[%2d] %s\n", i+1, service.Name)
		fmt.Printf("     ID=%s URL=%s managed=%v registeredWithAU=%v offersWU=%v defaultAU=%v\n",
			service.ServiceID, service.ServiceUrl, service.IsManaged, service.IsRegisteredWithAU,
			service.OffersWindowsUpdates, service.IsDefaultAUService)
	}
}

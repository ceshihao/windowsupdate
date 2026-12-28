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
	"github.com/go-ole/go-ole/oleutil"
)

// IInvalidProductLicenseException represents a search warning caused by an
// invalid product license. It extends IUpdateException with the affected
// product name.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nn-wuapi-iinvalidproductlicenseexception
type IInvalidProductLicenseException struct {
	*IUpdateException
	Product string
}

// ToInvalidProductLicenseException attempts to expose the
// IInvalidProductLicenseException members of a search warning.
// Returns nil, nil if the exception is not an invalid-product-license warning.
func (iUpdateException *IUpdateException) ToInvalidProductLicenseException() (*IInvalidProductLicenseException, error) {
	product, err := toStringErr(oleutil.GetProperty(iUpdateException.disp, "Product"))
	if err != nil {
		return nil, nil // Not an invalid product license exception
	}
	return &IInvalidProductLicenseException{
		IUpdateException: iUpdateException,
		Product:          product,
	}, nil
}

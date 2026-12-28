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

package windowsupdate

import (
	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// IWebProxy contains the HTTP proxy settings.
// https://docs.microsoft.com/en-us/windows/win32/api/wuapi/nn-wuapi-iwebproxy
type IWebProxy struct {
	disp               *ole.IDispatch
	Address            string
	AutoDetect         bool
	BypassList         []string
	BypassProxyOnLocal bool
	ReadOnly           bool
	UserName           string
}

func toIWebProxy(webProxyDisp *ole.IDispatch) (*IWebProxy, error) {
	var err error
	iWebProxy := &IWebProxy{
		disp: webProxyDisp,
	}

	if iWebProxy.Address, err = toStringErr(oleutil.GetProperty(webProxyDisp, "Address")); err != nil {
		return nil, err
	}

	if iWebProxy.AutoDetect, err = toBoolErr(oleutil.GetProperty(webProxyDisp, "AutoDetect")); err != nil {
		return nil, err
	}

	bypassListDisp, err := toIDispatchErr(oleutil.GetProperty(webProxyDisp, "BypassList"))
	if err != nil {
		return nil, err
	}
	if bypassListDisp != nil {
		if iWebProxy.BypassList, err = iStringCollectionToStringArrayErr(bypassListDisp, nil); err != nil {
			return nil, err
		}
	}

	if iWebProxy.BypassProxyOnLocal, err = toBoolErr(oleutil.GetProperty(webProxyDisp, "BypassProxyOnLocal")); err != nil {
		return nil, err
	}

	if iWebProxy.ReadOnly, err = toBoolErr(oleutil.GetProperty(webProxyDisp, "ReadOnly")); err != nil {
		return nil, err
	}

	if iWebProxy.UserName, err = toStringErr(oleutil.GetProperty(webProxyDisp, "UserName")); err != nil {
		return nil, err
	}

	return iWebProxy, nil
}

// PutAddress sets the address of the proxy server.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iwebproxy-put_address
func (iWebProxy *IWebProxy) PutAddress(value string) error {
	if _, err := oleutil.PutProperty(iWebProxy.disp, "Address", value); err != nil {
		return err
	}
	iWebProxy.Address = value
	return nil
}

// PutAutoDetect sets whether the proxy settings are automatically detected.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iwebproxy-put_autodetect
func (iWebProxy *IWebProxy) PutAutoDetect(value bool) error {
	if _, err := oleutil.PutProperty(iWebProxy.disp, "AutoDetect", value); err != nil {
		return err
	}
	iWebProxy.AutoDetect = value
	return nil
}

// PutBypassList sets the list of addresses that bypass the proxy server.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iwebproxy-put_bypasslist
func (iWebProxy *IWebProxy) PutBypassList(values []string) error {
	collection, err := NewStringCollection()
	if err != nil {
		return err
	}
	// WUA keeps its own reference to the collection, so drop the temporary one.
	defer collection.disp.Release()
	for _, value := range values {
		if _, err = collection.Add(value); err != nil {
			return err
		}
	}
	if _, err = oleutil.PutProperty(iWebProxy.disp, "BypassList", collection.disp); err != nil {
		return err
	}
	iWebProxy.BypassList = values
	return nil
}

// PutBypassProxyOnLocal sets whether the proxy is bypassed for local addresses.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iwebproxy-put_bypassproxyonlocal
func (iWebProxy *IWebProxy) PutBypassProxyOnLocal(value bool) error {
	if _, err := oleutil.PutProperty(iWebProxy.disp, "BypassProxyOnLocal", value); err != nil {
		return err
	}
	iWebProxy.BypassProxyOnLocal = value
	return nil
}

// PutUserName sets the user name for proxy authentication.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iwebproxy-put_username
func (iWebProxy *IWebProxy) PutUserName(value string) error {
	if _, err := oleutil.PutProperty(iWebProxy.disp, "UserName", value); err != nil {
		return err
	}
	iWebProxy.UserName = value
	return nil
}

// SetPassword sets the password for proxy authentication. The password is
// write-only and is never exposed as a property.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iwebproxy-setpassword
func (iWebProxy *IWebProxy) SetPassword(value string) error {
	_, err := oleutil.CallMethod(iWebProxy.disp, "SetPassword", value)
	return err
}

// PromptForCredentials prompts the user for proxy credentials. parentWindow
// may be nil when no owner window is available.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iwebproxy-promptforcredentials
func (iWebProxy *IWebProxy) PromptForCredentials(parentWindow *ole.IDispatch, title string) error {
	_, err := oleutil.CallMethod(iWebProxy.disp, "PromptForCredentials", parentWindow, title)
	return err
}

// PromptForCredentialsFromHwnd prompts the user for proxy credentials using a
// window handle as the owner of the dialog.
// https://learn.microsoft.com/en-us/windows/win32/api/wuapi/nf-wuapi-iwebproxy-promptforcredentialsfromhwnd
func (iWebProxy *IWebProxy) PromptForCredentialsFromHwnd(parentWindow uintptr, title string) error {
	_, err := oleutil.CallMethod(iWebProxy.disp, "PromptForCredentialsFromHwnd", uint64(parentWindow), title)
	return err
}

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

// ICategory represents the category to which an update belongs.
// https://docs.microsoft.com/en-us/windows/win32/api/wuapi/nn-wuapi-icategory
type ICategory struct {
	disp        *ole.IDispatch
	CategoryID  string
	Children    []*ICategory
	Description string
	Image       *IImageInformation
	Name        string
	Order       int32
	Parent      *ICategory
	Type        string
	Updates     []*IUpdate
}

// conversionState caches in-flight conversions keyed by dispatch pointer so
// cyclic object graphs (category Parent/Children/Updates <-> update Categories)
// terminate. Objects are registered before their properties are read, so a
// cycle resolves to the same struct, which is fully populated by the time the
// top-level conversion returns.
type conversionState struct {
	categories map[*ole.IDispatch]*ICategory
	updates    map[*ole.IDispatch]*IUpdate
	depth      int
}

// maxConversionDepth backstops cycles where COM hands out fresh dispatch
// pointers for the same logical object on each property read, which the
// pointer-keyed cache cannot detect. At the cap a bare partial object is
// returned (and not cached) instead of recursing further.
const maxConversionDepth = 32

func newConversionState() *conversionState {
	return &conversionState{
		categories: make(map[*ole.IDispatch]*ICategory),
		updates:    make(map[*ole.IDispatch]*IUpdate),
	}
}

func toICategories(categoriesDisp *ole.IDispatch) ([]*ICategory, error) {
	return toICategoriesWithState(categoriesDisp, newConversionState())
}

func toICategoriesWithState(categoriesDisp *ole.IDispatch, state *conversionState) ([]*ICategory, error) {
	count, err := toInt32Err(oleutil.GetProperty(categoriesDisp, "Count"))
	if err != nil {
		return nil, err
	}

	categories := make([]*ICategory, 0, count)
	for i := 0; i < int(count); i++ {
		categoryDisp, err := toIDispatchErr(oleutil.GetProperty(categoriesDisp, "Item", i))
		if err != nil {
			return nil, err
		}

		category, err := toICategoryWithState(categoryDisp, state)
		if err != nil {
			return nil, err
		}

		categories = append(categories, category)
	}
	return categories, nil
}

func toICategory(categoryDisp *ole.IDispatch) (*ICategory, error) {
	return toICategoryWithState(categoryDisp, newConversionState())
}

func toICategoryWithState(categoryDisp *ole.IDispatch, state *conversionState) (*ICategory, error) {
	if categoryDisp == nil {
		return nil, nil
	}
	if cached, ok := state.categories[categoryDisp]; ok {
		return cached, nil
	}
	iCategory := &ICategory{disp: categoryDisp}
	if state.depth >= maxConversionDepth {
		return iCategory, nil
	}
	state.categories[categoryDisp] = iCategory
	state.depth++
	defer func() { state.depth-- }()

	var err error

	if iCategory.CategoryID, err = toStringErr(oleutil.GetProperty(categoryDisp, "CategoryID")); err != nil {
		return nil, err
	}

	childrenDisp, err := toIDispatchErr(oleutil.GetProperty(categoryDisp, "Children"))
	if err != nil {
		return nil, err
	}
	if childrenDisp != nil {
		if iCategory.Children, err = toICategoriesWithState(childrenDisp, state); err != nil {
			return nil, err
		}
	}

	if iCategory.Description, err = toStringErr(oleutil.GetProperty(categoryDisp, "Description")); err != nil {
		return nil, err
	}

	imageDisp, err := toIDispatchErr(oleutil.GetProperty(categoryDisp, "Image"))
	if err != nil {
		return nil, err
	}
	if imageDisp != nil {
		if iCategory.Image, err = toIImageInformation(imageDisp); err != nil {
			return nil, err
		}
	}

	if iCategory.Name, err = toStringErr(oleutil.GetProperty(categoryDisp, "Name")); err != nil {
		return nil, err
	}

	if iCategory.Order, err = toInt32Err(oleutil.GetProperty(categoryDisp, "Order")); err != nil {
		return nil, err
	}

	parentDisp, err := toIDispatchErr(oleutil.GetProperty(categoryDisp, "Parent"))
	if err != nil {
		return nil, err
	}
	if parentDisp != nil {
		if iCategory.Parent, err = toICategoryWithState(parentDisp, state); err != nil {
			return nil, err
		}
	}

	if iCategory.Type, err = toStringErr(oleutil.GetProperty(categoryDisp, "Type")); err != nil {
		return nil, err
	}

	updatesDisp, err := toIDispatchErr(oleutil.GetProperty(categoryDisp, "Updates"))
	if err != nil {
		return nil, err
	}
	if updatesDisp != nil {
		if iCategory.Updates, err = toIUpdatesWithState(updatesDisp, state); err != nil {
			return nil, err
		}
	}

	return iCategory, nil
}

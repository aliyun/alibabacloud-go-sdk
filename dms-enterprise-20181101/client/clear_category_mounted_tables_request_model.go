// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iClearCategoryMountedTablesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategoryId(v int64) *ClearCategoryMountedTablesRequest
	GetCategoryId() *int64
	SetDryRun(v bool) *ClearCategoryMountedTablesRequest
	GetDryRun() *bool
}

type ClearCategoryMountedTablesRequest struct {
	// The ID of the category to be cleared. The category level is not limited. This operation only unmounts all tables under the specified category, including all its descendant categories. The category itself and its hierarchical structure remain unchanged. If the category does not exist, a 404 error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	CategoryId *int64 `json:"CategoryId,omitempty" xml:"CategoryId,omitempty"`
	// Specifies whether to perform a dry run. If this parameter is set to true, the system only counts the number of mount relationships and tables to be cleared without actually clearing them. Default value: false.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
}

func (s ClearCategoryMountedTablesRequest) String() string {
	return dara.Prettify(s)
}

func (s ClearCategoryMountedTablesRequest) GoString() string {
	return s.String()
}

func (s *ClearCategoryMountedTablesRequest) GetCategoryId() *int64 {
	return s.CategoryId
}

func (s *ClearCategoryMountedTablesRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ClearCategoryMountedTablesRequest) SetCategoryId(v int64) *ClearCategoryMountedTablesRequest {
	s.CategoryId = &v
	return s
}

func (s *ClearCategoryMountedTablesRequest) SetDryRun(v bool) *ClearCategoryMountedTablesRequest {
	s.DryRun = &v
	return s
}

func (s *ClearCategoryMountedTablesRequest) Validate() error {
	return dara.Validate(s)
}

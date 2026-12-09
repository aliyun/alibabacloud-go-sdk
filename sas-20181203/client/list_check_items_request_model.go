// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCheckItemsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckId(v int64) *ListCheckItemsRequest
	GetCheckId() *int64
	SetCheckShowName(v string) *ListCheckItemsRequest
	GetCheckShowName() *string
	SetCheckTypes(v []*string) *ListCheckItemsRequest
	GetCheckTypes() []*string
	SetCurrentPage(v int32) *ListCheckItemsRequest
	GetCurrentPage() *int32
	SetLang(v string) *ListCheckItemsRequest
	GetLang() *string
	SetPageSize(v int32) *ListCheckItemsRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListCheckItemsRequest
	GetResourceDirectoryAccountId() *int64
	SetStatuses(v []*string) *ListCheckItemsRequest
	GetStatuses() []*string
}

type ListCheckItemsRequest struct {
	// The ID of the check item.
	//
	// example:
	//
	// 100000000001
	CheckId *int64 `json:"CheckId,omitempty" xml:"CheckId,omitempty"`
	// The name of the custom check item.
	//
	// example:
	//
	// testCheckItemName
	CheckShowName *string `json:"CheckShowName,omitempty" xml:"CheckShowName,omitempty"`
	// The source type of the Threat Detection Service check item.
	CheckTypes []*string `json:"CheckTypes,omitempty" xml:"CheckTypes,omitempty" type:"Repeated"`
	// The page number of the current page to return during a paged query. For paging, pages start from **1**. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries to return on each page during a paged query. The default paging size is 20. If this parameter is left empty, 20 entries are returned by default.
	//
	// > Specify a value for this parameter.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The status of the check item.
	Statuses []*string `json:"Statuses,omitempty" xml:"Statuses,omitempty" type:"Repeated"`
}

func (s ListCheckItemsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCheckItemsRequest) GoString() string {
	return s.String()
}

func (s *ListCheckItemsRequest) GetCheckId() *int64 {
	return s.CheckId
}

func (s *ListCheckItemsRequest) GetCheckShowName() *string {
	return s.CheckShowName
}

func (s *ListCheckItemsRequest) GetCheckTypes() []*string {
	return s.CheckTypes
}

func (s *ListCheckItemsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListCheckItemsRequest) GetLang() *string {
	return s.Lang
}

func (s *ListCheckItemsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCheckItemsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListCheckItemsRequest) GetStatuses() []*string {
	return s.Statuses
}

func (s *ListCheckItemsRequest) SetCheckId(v int64) *ListCheckItemsRequest {
	s.CheckId = &v
	return s
}

func (s *ListCheckItemsRequest) SetCheckShowName(v string) *ListCheckItemsRequest {
	s.CheckShowName = &v
	return s
}

func (s *ListCheckItemsRequest) SetCheckTypes(v []*string) *ListCheckItemsRequest {
	s.CheckTypes = v
	return s
}

func (s *ListCheckItemsRequest) SetCurrentPage(v int32) *ListCheckItemsRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListCheckItemsRequest) SetLang(v string) *ListCheckItemsRequest {
	s.Lang = &v
	return s
}

func (s *ListCheckItemsRequest) SetPageSize(v int32) *ListCheckItemsRequest {
	s.PageSize = &v
	return s
}

func (s *ListCheckItemsRequest) SetResourceDirectoryAccountId(v int64) *ListCheckItemsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListCheckItemsRequest) SetStatuses(v []*string) *ListCheckItemsRequest {
	s.Statuses = v
	return s
}

func (s *ListCheckItemsRequest) Validate() error {
	return dara.Validate(s)
}

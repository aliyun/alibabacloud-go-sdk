// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAssetsPropertyItemRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBiz(v string) *GetAssetsPropertyItemRequest
	GetBiz() *string
	SetCurrentPage(v int32) *GetAssetsPropertyItemRequest
	GetCurrentPage() *int32
	SetForceFlush(v bool) *GetAssetsPropertyItemRequest
	GetForceFlush() *bool
	SetLang(v string) *GetAssetsPropertyItemRequest
	GetLang() *string
	SetPageSize(v int32) *GetAssetsPropertyItemRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *GetAssetsPropertyItemRequest
	GetResourceDirectoryAccountId() *int64
	SetSearchInfo(v string) *GetAssetsPropertyItemRequest
	GetSearchInfo() *string
	SetSearchItem(v string) *GetAssetsPropertyItemRequest
	GetSearchItem() *string
}

type GetAssetsPropertyItemRequest struct {
	// The type of Asset Fingerprints to query. Default value: **sca**. Valid values:
	//
	// - **lkm**: kernel module
	//
	// - **autorun**: startup item
	//
	// - **web_server**: website
	//
	// This parameter is required.
	//
	// example:
	//
	// lkm
	Biz *string `json:"Biz,omitempty" xml:"Biz,omitempty"`
	// The page number of the page to return. Default value: **1**, which indicates the first page.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies whether to forcibly refresh the data to be queried. Valid values:
	//
	// - **true**: Forcibly refreshes the data.
	//
	// - **false**: Does not forcibly refresh the data.
	//
	// example:
	//
	// false
	ForceFlush *bool `json:"ForceFlush,omitempty" xml:"ForceFlush,omitempty"`
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - zh: Chinese.
	//
	// - en: English.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries to return per page during paging in a paged query. The default number of entries per page is 20. If the PageSize parameter is left empty, 20 entries are returned by default.
	//
	// > We recommend that you specify a value for PageSize.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The content to query. You must enter different query content based on the value of **SearchItem**:
	//
	// - If **SearchItem*	- is set to **domain**, enter the domain name of the Asset Fingerprints.
	//
	// - If **SearchItem*	- is set to **module_name**, enter the module name of the Asset Fingerprints.
	//
	// - If **SearchItem*	- is set to **path**, enter the path of the startup item for the Asset Fingerprints.
	//
	// > You must use **SearchItem*	- and **SearchInfo*	- together. By specifying both parameters at the same time (Settings for only one parameter is invalid), you can view all data of the Asset Fingerprints with the specified name.
	//
	// example:
	//
	// /lib/systemd/s****
	SearchInfo *string `json:"SearchInfo,omitempty" xml:"SearchInfo,omitempty"`
	// The Settings for the conditional search type. You can specify different aggregation search conditions based on the **Biz*	- parameter. Valid values:
	//
	// - If **Biz*	- is set to **web_server**, **SearchItem*	- supports the following search conditions:
	//
	//     - **domain**: domain name
	//
	// - If **Biz*	- is set to **lkm**, **SearchItem*	- supports the following search conditions:
	//
	//     - **module_name**: module name
	//
	// - If **Biz*	- is set to **autorun**, **SearchItem*	- supports the following search conditions:
	//
	//     - **path**: path of the startup item
	//
	// > You must use **SearchItem*	- and **SearchInfo*	- together. By specifying both parameters at the same time (Settings for only one parameter is invalid), you can view all data of the Asset Fingerprints with the specified name.
	//
	// example:
	//
	// path
	SearchItem *string `json:"SearchItem,omitempty" xml:"SearchItem,omitempty"`
}

func (s GetAssetsPropertyItemRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAssetsPropertyItemRequest) GoString() string {
	return s.String()
}

func (s *GetAssetsPropertyItemRequest) GetBiz() *string {
	return s.Biz
}

func (s *GetAssetsPropertyItemRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *GetAssetsPropertyItemRequest) GetForceFlush() *bool {
	return s.ForceFlush
}

func (s *GetAssetsPropertyItemRequest) GetLang() *string {
	return s.Lang
}

func (s *GetAssetsPropertyItemRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetAssetsPropertyItemRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAssetsPropertyItemRequest) GetSearchInfo() *string {
	return s.SearchInfo
}

func (s *GetAssetsPropertyItemRequest) GetSearchItem() *string {
	return s.SearchItem
}

func (s *GetAssetsPropertyItemRequest) SetBiz(v string) *GetAssetsPropertyItemRequest {
	s.Biz = &v
	return s
}

func (s *GetAssetsPropertyItemRequest) SetCurrentPage(v int32) *GetAssetsPropertyItemRequest {
	s.CurrentPage = &v
	return s
}

func (s *GetAssetsPropertyItemRequest) SetForceFlush(v bool) *GetAssetsPropertyItemRequest {
	s.ForceFlush = &v
	return s
}

func (s *GetAssetsPropertyItemRequest) SetLang(v string) *GetAssetsPropertyItemRequest {
	s.Lang = &v
	return s
}

func (s *GetAssetsPropertyItemRequest) SetPageSize(v int32) *GetAssetsPropertyItemRequest {
	s.PageSize = &v
	return s
}

func (s *GetAssetsPropertyItemRequest) SetResourceDirectoryAccountId(v int64) *GetAssetsPropertyItemRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAssetsPropertyItemRequest) SetSearchInfo(v string) *GetAssetsPropertyItemRequest {
	s.SearchInfo = &v
	return s
}

func (s *GetAssetsPropertyItemRequest) SetSearchItem(v string) *GetAssetsPropertyItemRequest {
	s.SearchItem = &v
	return s
}

func (s *GetAssetsPropertyItemRequest) Validate() error {
	return dara.Validate(s)
}

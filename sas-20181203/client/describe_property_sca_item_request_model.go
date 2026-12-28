// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePropertyScaItemRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBiz(v string) *DescribePropertyScaItemRequest
	GetBiz() *string
	SetCurrentPage(v int32) *DescribePropertyScaItemRequest
	GetCurrentPage() *int32
	SetForceFlush(v bool) *DescribePropertyScaItemRequest
	GetForceFlush() *bool
	SetLang(v string) *DescribePropertyScaItemRequest
	GetLang() *string
	SetPageSize(v int32) *DescribePropertyScaItemRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribePropertyScaItemRequest
	GetResourceDirectoryAccountId() *int64
	SetSearchInfo(v string) *DescribePropertyScaItemRequest
	GetSearchInfo() *string
	SetSearchItem(v string) *DescribePropertyScaItemRequest
	GetSearchItem() *string
}

type DescribePropertyScaItemRequest struct {
	// Specifies the type of asset fingerprint to query. Default value: **sca**. Valid values:
	//
	// - **sca**: middleware
	//
	// - **sca_database**: database
	//
	// - **sca_web**: web service
	//
	// > If you do not specify this parameter, the default value **sca*	- is used, which indicates that middleware in Asset Fingerprints is queried.
	//
	// example:
	//
	// sca
	Biz *string `json:"Biz,omitempty" xml:"Biz,omitempty"`
	// Specifies the page number of the page to return. Default value: **1**, which indicates the first page.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies whether to forcibly refresh the data to be queried. Valid values:
	//
	// - **true**: forcibly refreshes the data.
	//
	// - **false**: does not forcibly refresh the data.
	//
	// example:
	//
	// false
	ForceFlush *bool `json:"ForceFlush,omitempty" xml:"ForceFlush,omitempty"`
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// Specifies the maximum number of entries to return on each page in a paged query.
	//
	// > We recommend that you specify a value for PageSize during paging.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies the search content. You must enter different search content based on the value of **SearchItem**:
	//
	// - If **SearchItem*	- is set to **name**, you must enter the name of the asset fingerprint.
	//
	// - If **SearchItem*	- is set to **type**, you must select the type of the asset fingerprint to query. Valid values:
	//
	//     - **system_service**: system service
	//
	//     - **software_library**: software library
	//
	//     - **docker_component**: container component
	//
	//     - **database**: database
	//
	//     - **web_container**: web container
	//
	//     - **jar**: JAR package
	//
	//     - **web_framework**: web framework
	//
	// > You must use **SearchItem*	- and **SearchInfo*	- together. By specifying both parameters, you can view all data of Asset Fingerprints that match the specified name or type. Specifying only one of the parameters does not take effect.
	//
	// example:
	//
	// system_service
	SearchInfo *string `json:"SearchInfo,omitempty" xml:"SearchInfo,omitempty"`
	// Specifies the type of the search condition. Valid values:
	//
	// - **name**: the name of the middleware, database, or web service.
	//
	// - **type**: the type of the middleware, database, or web service.
	//
	// > You must use **SearchItem*	- and **SearchInfo*	- together. By specifying both parameters, you can view all data of Asset Fingerprints that match the specified name or type. Specifying only one of the parameters does not take effect.
	//
	// example:
	//
	// type
	SearchItem *string `json:"SearchItem,omitempty" xml:"SearchItem,omitempty"`
}

func (s DescribePropertyScaItemRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribePropertyScaItemRequest) GoString() string {
	return s.String()
}

func (s *DescribePropertyScaItemRequest) GetBiz() *string {
	return s.Biz
}

func (s *DescribePropertyScaItemRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribePropertyScaItemRequest) GetForceFlush() *bool {
	return s.ForceFlush
}

func (s *DescribePropertyScaItemRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribePropertyScaItemRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribePropertyScaItemRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribePropertyScaItemRequest) GetSearchInfo() *string {
	return s.SearchInfo
}

func (s *DescribePropertyScaItemRequest) GetSearchItem() *string {
	return s.SearchItem
}

func (s *DescribePropertyScaItemRequest) SetBiz(v string) *DescribePropertyScaItemRequest {
	s.Biz = &v
	return s
}

func (s *DescribePropertyScaItemRequest) SetCurrentPage(v int32) *DescribePropertyScaItemRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribePropertyScaItemRequest) SetForceFlush(v bool) *DescribePropertyScaItemRequest {
	s.ForceFlush = &v
	return s
}

func (s *DescribePropertyScaItemRequest) SetLang(v string) *DescribePropertyScaItemRequest {
	s.Lang = &v
	return s
}

func (s *DescribePropertyScaItemRequest) SetPageSize(v int32) *DescribePropertyScaItemRequest {
	s.PageSize = &v
	return s
}

func (s *DescribePropertyScaItemRequest) SetResourceDirectoryAccountId(v int64) *DescribePropertyScaItemRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribePropertyScaItemRequest) SetSearchInfo(v string) *DescribePropertyScaItemRequest {
	s.SearchInfo = &v
	return s
}

func (s *DescribePropertyScaItemRequest) SetSearchItem(v string) *DescribePropertyScaItemRequest {
	s.SearchItem = &v
	return s
}

func (s *DescribePropertyScaItemRequest) Validate() error {
	return dara.Validate(s)
}

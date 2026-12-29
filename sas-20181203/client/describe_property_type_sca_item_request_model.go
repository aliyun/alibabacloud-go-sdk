// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePropertyTypeScaItemRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribePropertyTypeScaItemRequest
	GetCurrentPage() *int32
	SetLang(v string) *DescribePropertyTypeScaItemRequest
	GetLang() *string
	SetPageSize(v int32) *DescribePropertyTypeScaItemRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribePropertyTypeScaItemRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribePropertyTypeScaItemRequest struct {
	// The number of the page to return. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The language of the request and response messages. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries to return on each page during paging. In a paged query, the default value is 20. If you leave this parameter empty, 20 entries are returned by default.
	//
	// > Specify a value for PageSize.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribePropertyTypeScaItemRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribePropertyTypeScaItemRequest) GoString() string {
	return s.String()
}

func (s *DescribePropertyTypeScaItemRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribePropertyTypeScaItemRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribePropertyTypeScaItemRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribePropertyTypeScaItemRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribePropertyTypeScaItemRequest) SetCurrentPage(v int32) *DescribePropertyTypeScaItemRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribePropertyTypeScaItemRequest) SetLang(v string) *DescribePropertyTypeScaItemRequest {
	s.Lang = &v
	return s
}

func (s *DescribePropertyTypeScaItemRequest) SetPageSize(v int32) *DescribePropertyTypeScaItemRequest {
	s.PageSize = &v
	return s
}

func (s *DescribePropertyTypeScaItemRequest) SetResourceDirectoryAccountId(v int64) *DescribePropertyTypeScaItemRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribePropertyTypeScaItemRequest) Validate() error {
	return dara.Validate(s)
}

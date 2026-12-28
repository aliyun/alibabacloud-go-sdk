// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAddressBookRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetMemberUids(v []*int64) *DescribeAddressBookRequest
	GetAssetMemberUids() []*int64
	SetContainPort(v string) *DescribeAddressBookRequest
	GetContainPort() *string
	SetCurrentPage(v string) *DescribeAddressBookRequest
	GetCurrentPage() *string
	SetGroupType(v string) *DescribeAddressBookRequest
	GetGroupType() *string
	SetGroupUuid(v string) *DescribeAddressBookRequest
	GetGroupUuid() *string
	SetLang(v string) *DescribeAddressBookRequest
	GetLang() *string
	SetPageSize(v string) *DescribeAddressBookRequest
	GetPageSize() *string
	SetQuery(v string) *DescribeAddressBookRequest
	GetQuery() *string
}

type DescribeAddressBookRequest struct {
	// The list of member accounts in the asset address book.
	AssetMemberUids []*int64 `json:"AssetMemberUids,omitempty" xml:"AssetMemberUids,omitempty" type:"Repeated"`
	// The port contained in the address books to query. This parameter takes effect only when the **GroupType*	- parameter is set to **port**.
	//
	// example:
	//
	// 80
	ContainPort *string `json:"ContainPort,omitempty" xml:"ContainPort,omitempty"`
	// The Settings for the page number of the current page during paging in a paged query.
	//
	// Default value: 1. This value indicates that data on the first page is returned.
	//
	// example:
	//
	// 1
	CurrentPage *string `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The type of the address book.
	//
	// > If you do not specify this parameter, IP address books and ECS tag-based address books are queried.
	//
	// example:
	//
	// ip
	GroupType *string `json:"GroupType,omitempty" xml:"GroupType,omitempty"`
	// The unique ID of the address book.
	//
	// example:
	//
	// f04ac7ce-628b-4cb7-be61-310222b7****
	GroupUuid *string `json:"GroupUuid,omitempty" xml:"GroupUuid,omitempty"`
	// The language of the address book description.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The Settings for the number of address books contained on each page during paging in a paged query.
	//
	// Default value: 10. This value indicates that 10 results are returned on each page. Maximum value: 50.
	//
	// example:
	//
	// 10
	PageSize *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The search condition. Enter the information about the address book that you want to query.
	//
	// example:
	//
	// 192.0.XX.XX
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s DescribeAddressBookRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAddressBookRequest) GoString() string {
	return s.String()
}

func (s *DescribeAddressBookRequest) GetAssetMemberUids() []*int64 {
	return s.AssetMemberUids
}

func (s *DescribeAddressBookRequest) GetContainPort() *string {
	return s.ContainPort
}

func (s *DescribeAddressBookRequest) GetCurrentPage() *string {
	return s.CurrentPage
}

func (s *DescribeAddressBookRequest) GetGroupType() *string {
	return s.GroupType
}

func (s *DescribeAddressBookRequest) GetGroupUuid() *string {
	return s.GroupUuid
}

func (s *DescribeAddressBookRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeAddressBookRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *DescribeAddressBookRequest) GetQuery() *string {
	return s.Query
}

func (s *DescribeAddressBookRequest) SetAssetMemberUids(v []*int64) *DescribeAddressBookRequest {
	s.AssetMemberUids = v
	return s
}

func (s *DescribeAddressBookRequest) SetContainPort(v string) *DescribeAddressBookRequest {
	s.ContainPort = &v
	return s
}

func (s *DescribeAddressBookRequest) SetCurrentPage(v string) *DescribeAddressBookRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeAddressBookRequest) SetGroupType(v string) *DescribeAddressBookRequest {
	s.GroupType = &v
	return s
}

func (s *DescribeAddressBookRequest) SetGroupUuid(v string) *DescribeAddressBookRequest {
	s.GroupUuid = &v
	return s
}

func (s *DescribeAddressBookRequest) SetLang(v string) *DescribeAddressBookRequest {
	s.Lang = &v
	return s
}

func (s *DescribeAddressBookRequest) SetPageSize(v string) *DescribeAddressBookRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeAddressBookRequest) SetQuery(v string) *DescribeAddressBookRequest {
	s.Query = &v
	return s
}

func (s *DescribeAddressBookRequest) Validate() error {
	return dara.Validate(s)
}

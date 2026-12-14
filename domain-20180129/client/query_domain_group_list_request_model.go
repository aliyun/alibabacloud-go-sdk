// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryDomainGroupListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomainGroupName(v string) *QueryDomainGroupListRequest
	GetDomainGroupName() *string
	SetLang(v string) *QueryDomainGroupListRequest
	GetLang() *string
	SetOrderByType(v string) *QueryDomainGroupListRequest
	GetOrderByType() *string
	SetOrderKeyType(v string) *QueryDomainGroupListRequest
	GetOrderKeyType() *string
	SetShowDeletingGroup(v bool) *QueryDomainGroupListRequest
	GetShowDeletingGroup() *bool
	SetUserClientIp(v string) *QueryDomainGroupListRequest
	GetUserClientIp() *string
}

type QueryDomainGroupListRequest struct {
	// The custom name of the domain name group.
	//
	// example:
	//
	// Default group
	DomainGroupName *string `json:"DomainGroupName,omitempty" xml:"DomainGroupName,omitempty"`
	// The language of the error message returned by the API. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// Default value: **en**.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The sort order of domain name groups. A value of ASC specifies ascending order, and other values specify descending order.
	//
	// example:
	//
	// ASC
	OrderByType *string `json:"OrderByType,omitempty" xml:"OrderByType,omitempty"`
	// The field by which to sort domain name groups. A value of groupName sorts by group name, updateTime sorts by update time, and other values sort by creation time.
	//
	// example:
	//
	// groupName
	OrderKeyType *string `json:"OrderKeyType,omitempty" xml:"OrderKeyType,omitempty"`
	// Specifies whether to display domain name groups that are being deleted. Valid values:
	//
	// - **false**: No.
	//
	// - **true**: Yes.
	//
	// Default value: **false**.
	//
	// example:
	//
	// false
	ShowDeletingGroup *bool `json:"ShowDeletingGroup,omitempty" xml:"ShowDeletingGroup,omitempty"`
	// The IP address of the client. You can set this parameter to **127.0.0.1**.
	//
	// example:
	//
	// 127.0.0.1
	UserClientIp *string `json:"UserClientIp,omitempty" xml:"UserClientIp,omitempty"`
}

func (s QueryDomainGroupListRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryDomainGroupListRequest) GoString() string {
	return s.String()
}

func (s *QueryDomainGroupListRequest) GetDomainGroupName() *string {
	return s.DomainGroupName
}

func (s *QueryDomainGroupListRequest) GetLang() *string {
	return s.Lang
}

func (s *QueryDomainGroupListRequest) GetOrderByType() *string {
	return s.OrderByType
}

func (s *QueryDomainGroupListRequest) GetOrderKeyType() *string {
	return s.OrderKeyType
}

func (s *QueryDomainGroupListRequest) GetShowDeletingGroup() *bool {
	return s.ShowDeletingGroup
}

func (s *QueryDomainGroupListRequest) GetUserClientIp() *string {
	return s.UserClientIp
}

func (s *QueryDomainGroupListRequest) SetDomainGroupName(v string) *QueryDomainGroupListRequest {
	s.DomainGroupName = &v
	return s
}

func (s *QueryDomainGroupListRequest) SetLang(v string) *QueryDomainGroupListRequest {
	s.Lang = &v
	return s
}

func (s *QueryDomainGroupListRequest) SetOrderByType(v string) *QueryDomainGroupListRequest {
	s.OrderByType = &v
	return s
}

func (s *QueryDomainGroupListRequest) SetOrderKeyType(v string) *QueryDomainGroupListRequest {
	s.OrderKeyType = &v
	return s
}

func (s *QueryDomainGroupListRequest) SetShowDeletingGroup(v bool) *QueryDomainGroupListRequest {
	s.ShowDeletingGroup = &v
	return s
}

func (s *QueryDomainGroupListRequest) SetUserClientIp(v string) *QueryDomainGroupListRequest {
	s.UserClientIp = &v
	return s
}

func (s *QueryDomainGroupListRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserInvitationCodesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdDomain(v string) *ListUserInvitationCodesRequest
	GetAdDomain() *string
	SetEndUserId(v string) *ListUserInvitationCodesRequest
	GetEndUserId() *string
	SetInvitationCode(v string) *ListUserInvitationCodesRequest
	GetInvitationCode() *string
	SetPageNumber(v int32) *ListUserInvitationCodesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListUserInvitationCodesRequest
	GetPageSize() *int32
	SetSearchKeyword(v string) *ListUserInvitationCodesRequest
	GetSearchKeyword() *string
	SetStatus(v string) *ListUserInvitationCodesRequest
	GetStatus() *string
	SetTerminalGroupId(v string) *ListUserInvitationCodesRequest
	GetTerminalGroupId() *string
	SetUserName(v string) *ListUserInvitationCodesRequest
	GetUserName() *string
	SetUserType(v string) *ListUserInvitationCodesRequest
	GetUserType() *string
}

type ListUserInvitationCodesRequest struct {
	// Filters by enterprise AD domain name (applicable only to AD accounts). If this parameter is not specified, no filtering is performed.
	//
	// example:
	//
	// corp.example.com
	AdDomain *string `json:"AdDomain,omitempty" xml:"AdDomain,omitempty"`
	// The user logon name. Queries all matching records of the user by exact match of the logon name.
	//
	// example:
	//
	// user-001
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// The user-specific eight-digit management invitation code. Exact match is performed as a string, and leading zeros are retained.
	//
	// example:
	//
	// 01234567
	InvitationCode *string `json:"InvitationCode,omitempty" xml:"InvitationCode,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Specifies the keyword for exact matching of the invitation code or the user logon name EndUserId. Leading and trailing whitespaces are removed.
	//
	// example:
	//
	// user-001
	SearchKeyword *string `json:"SearchKeyword,omitempty" xml:"SearchKeyword,omitempty"`
	// Filters by usage status. ACTIVE indicates that the binding is not completed, and USED indicates that the binding is completed. To determine whether the code has expired, read Expired.
	//
	// example:
	//
	// USED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Filters by the ID of the terminal group to which the invitation code belongs.
	//
	// example:
	//
	// tg-example
	TerminalGroupId *string `json:"TerminalGroupId,omitempty" xml:"TerminalGroupId,omitempty"`
	// The display name used to search for the user. If no matching user is found, an empty list is returned.
	//
	// example:
	//
	// Xiaoyun
	UserName *string `json:"UserName,omitempty" xml:"UserName,omitempty"`
	// Filters by account type. Valid values: SIMPLE (convenience account) and AD (enterprise AD domain account). If this parameter is not specified, no filtering is performed.
	//
	// example:
	//
	// AD
	UserType *string `json:"UserType,omitempty" xml:"UserType,omitempty"`
}

func (s ListUserInvitationCodesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUserInvitationCodesRequest) GoString() string {
	return s.String()
}

func (s *ListUserInvitationCodesRequest) GetAdDomain() *string {
	return s.AdDomain
}

func (s *ListUserInvitationCodesRequest) GetEndUserId() *string {
	return s.EndUserId
}

func (s *ListUserInvitationCodesRequest) GetInvitationCode() *string {
	return s.InvitationCode
}

func (s *ListUserInvitationCodesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListUserInvitationCodesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListUserInvitationCodesRequest) GetSearchKeyword() *string {
	return s.SearchKeyword
}

func (s *ListUserInvitationCodesRequest) GetStatus() *string {
	return s.Status
}

func (s *ListUserInvitationCodesRequest) GetTerminalGroupId() *string {
	return s.TerminalGroupId
}

func (s *ListUserInvitationCodesRequest) GetUserName() *string {
	return s.UserName
}

func (s *ListUserInvitationCodesRequest) GetUserType() *string {
	return s.UserType
}

func (s *ListUserInvitationCodesRequest) SetAdDomain(v string) *ListUserInvitationCodesRequest {
	s.AdDomain = &v
	return s
}

func (s *ListUserInvitationCodesRequest) SetEndUserId(v string) *ListUserInvitationCodesRequest {
	s.EndUserId = &v
	return s
}

func (s *ListUserInvitationCodesRequest) SetInvitationCode(v string) *ListUserInvitationCodesRequest {
	s.InvitationCode = &v
	return s
}

func (s *ListUserInvitationCodesRequest) SetPageNumber(v int32) *ListUserInvitationCodesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListUserInvitationCodesRequest) SetPageSize(v int32) *ListUserInvitationCodesRequest {
	s.PageSize = &v
	return s
}

func (s *ListUserInvitationCodesRequest) SetSearchKeyword(v string) *ListUserInvitationCodesRequest {
	s.SearchKeyword = &v
	return s
}

func (s *ListUserInvitationCodesRequest) SetStatus(v string) *ListUserInvitationCodesRequest {
	s.Status = &v
	return s
}

func (s *ListUserInvitationCodesRequest) SetTerminalGroupId(v string) *ListUserInvitationCodesRequest {
	s.TerminalGroupId = &v
	return s
}

func (s *ListUserInvitationCodesRequest) SetUserName(v string) *ListUserInvitationCodesRequest {
	s.UserName = &v
	return s
}

func (s *ListUserInvitationCodesRequest) SetUserType(v string) *ListUserInvitationCodesRequest {
	s.UserType = &v
	return s
}

func (s *ListUserInvitationCodesRequest) Validate() error {
	return dara.Validate(s)
}

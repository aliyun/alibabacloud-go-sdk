// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserBindInfosRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdDomain(v string) *ListUserBindInfosRequest
	GetAdDomain() *string
	SetClientType(v int32) *ListUserBindInfosRequest
	GetClientType() *int32
	SetDirectoryId(v string) *ListUserBindInfosRequest
	GetDirectoryId() *string
	SetEndUserIds(v []*string) *ListUserBindInfosRequest
	GetEndUserIds() []*string
	SetMainBizType(v string) *ListUserBindInfosRequest
	GetMainBizType() *string
	SetUserType(v string) *ListUserBindInfosRequest
	GetUserType() *string
}

type ListUserBindInfosRequest struct {
	// The Active Directory (AD) domain.
	//
	// example:
	//
	// ad.example.com
	AdDomain *string `json:"AdDomain,omitempty" xml:"AdDomain,omitempty"`
	// The client type. Valid values:
	//
	// - 1: Zero client.
	//
	// - 2: Software client.
	//
	// example:
	//
	// 1
	ClientType *int32 `json:"ClientType,omitempty" xml:"ClientType,omitempty"`
	// directoryId
	//
	// example:
	//
	// d-83k2example
	DirectoryId *string `json:"DirectoryId,omitempty" xml:"DirectoryId,omitempty"`
	// The list of user logon identifiers.
	EndUserIds []*string `json:"EndUserIds,omitempty" xml:"EndUserIds,omitempty" type:"Repeated"`
	// The main business type.
	//
	// example:
	//
	// enterprise
	MainBizType *string `json:"MainBizType,omitempty" xml:"MainBizType,omitempty"`
	// The user type. Valid values: SIMPLE and AD.
	//
	// example:
	//
	// SIMPLE
	UserType *string `json:"UserType,omitempty" xml:"UserType,omitempty"`
}

func (s ListUserBindInfosRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUserBindInfosRequest) GoString() string {
	return s.String()
}

func (s *ListUserBindInfosRequest) GetAdDomain() *string {
	return s.AdDomain
}

func (s *ListUserBindInfosRequest) GetClientType() *int32 {
	return s.ClientType
}

func (s *ListUserBindInfosRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *ListUserBindInfosRequest) GetEndUserIds() []*string {
	return s.EndUserIds
}

func (s *ListUserBindInfosRequest) GetMainBizType() *string {
	return s.MainBizType
}

func (s *ListUserBindInfosRequest) GetUserType() *string {
	return s.UserType
}

func (s *ListUserBindInfosRequest) SetAdDomain(v string) *ListUserBindInfosRequest {
	s.AdDomain = &v
	return s
}

func (s *ListUserBindInfosRequest) SetClientType(v int32) *ListUserBindInfosRequest {
	s.ClientType = &v
	return s
}

func (s *ListUserBindInfosRequest) SetDirectoryId(v string) *ListUserBindInfosRequest {
	s.DirectoryId = &v
	return s
}

func (s *ListUserBindInfosRequest) SetEndUserIds(v []*string) *ListUserBindInfosRequest {
	s.EndUserIds = v
	return s
}

func (s *ListUserBindInfosRequest) SetMainBizType(v string) *ListUserBindInfosRequest {
	s.MainBizType = &v
	return s
}

func (s *ListUserBindInfosRequest) SetUserType(v string) *ListUserBindInfosRequest {
	s.UserType = &v
	return s
}

func (s *ListUserBindInfosRequest) Validate() error {
	return dara.Validate(s)
}

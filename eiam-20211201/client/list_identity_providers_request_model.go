// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIdentityProvidersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDirection(v string) *ListIdentityProvidersRequest
	GetDirection() *string
	SetIdentityProviderType(v string) *ListIdentityProvidersRequest
	GetIdentityProviderType() *string
	SetInstanceId(v string) *ListIdentityProvidersRequest
	GetInstanceId() *string
	SetPageNumber(v int64) *ListIdentityProvidersRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *ListIdentityProvidersRequest
	GetPageSize() *int64
}

type ListIdentityProvidersRequest struct {
	// The direction of the identity provider.
	//
	// example:
	//
	// pull
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// Filters identity providers by an exact identity provider type URN. This parameter can be used with Direction. If this parameter is omitted, all visible types are queried.
	//
	// example:
	//
	// urn:alibaba:idaas:idp:alibaba:dingtalk:orgapp:pull
	IdentityProviderType *string `json:"IdentityProviderType,omitempty" xml:"IdentityProviderType,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// idaas_ue2jvisn35ea5lmthk267xxxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The page size.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListIdentityProvidersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIdentityProvidersRequest) GoString() string {
	return s.String()
}

func (s *ListIdentityProvidersRequest) GetDirection() *string {
	return s.Direction
}

func (s *ListIdentityProvidersRequest) GetIdentityProviderType() *string {
	return s.IdentityProviderType
}

func (s *ListIdentityProvidersRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListIdentityProvidersRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListIdentityProvidersRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListIdentityProvidersRequest) SetDirection(v string) *ListIdentityProvidersRequest {
	s.Direction = &v
	return s
}

func (s *ListIdentityProvidersRequest) SetIdentityProviderType(v string) *ListIdentityProvidersRequest {
	s.IdentityProviderType = &v
	return s
}

func (s *ListIdentityProvidersRequest) SetInstanceId(v string) *ListIdentityProvidersRequest {
	s.InstanceId = &v
	return s
}

func (s *ListIdentityProvidersRequest) SetPageNumber(v int64) *ListIdentityProvidersRequest {
	s.PageNumber = &v
	return s
}

func (s *ListIdentityProvidersRequest) SetPageSize(v int64) *ListIdentityProvidersRequest {
	s.PageSize = &v
	return s
}

func (s *ListIdentityProvidersRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInstagramUserInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustSpaceId(v string) *GetInstagramUserInfoRequest
	GetCustSpaceId() *string
	SetQueryId(v string) *GetInstagramUserInfoRequest
	GetQueryId() *string
}

type GetInstagramUserInfoRequest struct {
	// The SpaceId of the ISV sub-customer.
	//
	// This parameter is required.
	//
	// example:
	//
	// cams-xd***
	CustSpaceId *string `json:"CustSpaceId,omitempty" xml:"CustSpaceId,omitempty"`
	// The query ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 989978****
	QueryId *string `json:"QueryId,omitempty" xml:"QueryId,omitempty"`
}

func (s GetInstagramUserInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetInstagramUserInfoRequest) GoString() string {
	return s.String()
}

func (s *GetInstagramUserInfoRequest) GetCustSpaceId() *string {
	return s.CustSpaceId
}

func (s *GetInstagramUserInfoRequest) GetQueryId() *string {
	return s.QueryId
}

func (s *GetInstagramUserInfoRequest) SetCustSpaceId(v string) *GetInstagramUserInfoRequest {
	s.CustSpaceId = &v
	return s
}

func (s *GetInstagramUserInfoRequest) SetQueryId(v string) *GetInstagramUserInfoRequest {
	s.QueryId = &v
	return s
}

func (s *GetInstagramUserInfoRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMessengerUserInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustSpaceId(v string) *GetMessengerUserInfoRequest
	GetCustSpaceId() *string
	SetQueryId(v string) *GetMessengerUserInfoRequest
	GetQueryId() *string
}

type GetMessengerUserInfoRequest struct {
	// The space ID of the ISV sub-customer or the instance ID of the direct customer.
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
	// 6558***
	QueryId *string `json:"QueryId,omitempty" xml:"QueryId,omitempty"`
}

func (s GetMessengerUserInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMessengerUserInfoRequest) GoString() string {
	return s.String()
}

func (s *GetMessengerUserInfoRequest) GetCustSpaceId() *string {
	return s.CustSpaceId
}

func (s *GetMessengerUserInfoRequest) GetQueryId() *string {
	return s.QueryId
}

func (s *GetMessengerUserInfoRequest) SetCustSpaceId(v string) *GetMessengerUserInfoRequest {
	s.CustSpaceId = &v
	return s
}

func (s *GetMessengerUserInfoRequest) SetQueryId(v string) *GetMessengerUserInfoRequest {
	s.QueryId = &v
	return s
}

func (s *GetMessengerUserInfoRequest) Validate() error {
	return dara.Validate(s)
}

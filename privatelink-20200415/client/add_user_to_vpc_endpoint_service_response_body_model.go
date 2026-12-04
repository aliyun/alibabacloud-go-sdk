// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddUserToVpcEndpointServiceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *AddUserToVpcEndpointServiceResponseBody
	GetRequestId() *string
	SetUserARN(v string) *AddUserToVpcEndpointServiceResponseBody
	GetUserARN() *string
	SetUserId(v int64) *AddUserToVpcEndpointServiceResponseBody
	GetUserId() *int64
}

type AddUserToVpcEndpointServiceResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// 0ED8D006-F706-4D23-88ED-E11ED28DCAC0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The service whitelist in ARN format that is added in this authorization.
	//
	// example:
	//
	// acs:ram:*::*
	UserARN *string `json:"userARN,omitempty" xml:"userARN,omitempty"`
	// The service whitelist in UID format that is added in this authorization.
	//
	// example:
	//
	// 12345678
	UserId *int64 `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s AddUserToVpcEndpointServiceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddUserToVpcEndpointServiceResponseBody) GoString() string {
	return s.String()
}

func (s *AddUserToVpcEndpointServiceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddUserToVpcEndpointServiceResponseBody) GetUserARN() *string {
	return s.UserARN
}

func (s *AddUserToVpcEndpointServiceResponseBody) GetUserId() *int64 {
	return s.UserId
}

func (s *AddUserToVpcEndpointServiceResponseBody) SetRequestId(v string) *AddUserToVpcEndpointServiceResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddUserToVpcEndpointServiceResponseBody) SetUserARN(v string) *AddUserToVpcEndpointServiceResponseBody {
	s.UserARN = &v
	return s
}

func (s *AddUserToVpcEndpointServiceResponseBody) SetUserId(v int64) *AddUserToVpcEndpointServiceResponseBody {
	s.UserId = &v
	return s
}

func (s *AddUserToVpcEndpointServiceResponseBody) Validate() error {
	return dara.Validate(s)
}

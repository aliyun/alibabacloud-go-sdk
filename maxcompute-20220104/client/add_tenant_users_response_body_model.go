// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddTenantUsersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *AddTenantUsersResponseBody
	GetData() *string
	SetRequestId(v string) *AddTenantUsersResponseBody
	GetRequestId() *string
}

type AddTenantUsersResponseBody struct {
	// Returns success if the operation succeeds.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The unique identifier of the API request. Provide this identifier when troubleshooting API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s AddTenantUsersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddTenantUsersResponseBody) GoString() string {
	return s.String()
}

func (s *AddTenantUsersResponseBody) GetData() *string {
	return s.Data
}

func (s *AddTenantUsersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddTenantUsersResponseBody) SetData(v string) *AddTenantUsersResponseBody {
	s.Data = &v
	return s
}

func (s *AddTenantUsersResponseBody) SetRequestId(v string) *AddTenantUsersResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddTenantUsersResponseBody) Validate() error {
	return dara.Validate(s)
}

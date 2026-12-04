// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveTenantUsersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *RemoveTenantUsersResponseBody
	GetData() *string
	SetRequestId(v string) *RemoveTenantUsersResponseBody
	GetRequestId() *string
}

type RemoveTenantUsersResponseBody struct {
	// Returns success if the operation succeeds.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The unique identifier of the API request. You can provide this identifier when troubleshooting call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s RemoveTenantUsersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveTenantUsersResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveTenantUsersResponseBody) GetData() *string {
	return s.Data
}

func (s *RemoveTenantUsersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveTenantUsersResponseBody) SetData(v string) *RemoveTenantUsersResponseBody {
	s.Data = &v
	return s
}

func (s *RemoveTenantUsersResponseBody) SetRequestId(v string) *RemoveTenantUsersResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveTenantUsersResponseBody) Validate() error {
	return dara.Validate(s)
}

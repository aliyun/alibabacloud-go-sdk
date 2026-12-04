// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTenantRolesToUserResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *UpdateTenantRolesToUserResponseBody
	GetData() *string
	SetRequestId(v string) *UpdateTenantRolesToUserResponseBody
	GetRequestId() *string
}

type UpdateTenantRolesToUserResponseBody struct {
	// Returns success if the operation is successful.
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

func (s UpdateTenantRolesToUserResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateTenantRolesToUserResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateTenantRolesToUserResponseBody) GetData() *string {
	return s.Data
}

func (s *UpdateTenantRolesToUserResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateTenantRolesToUserResponseBody) SetData(v string) *UpdateTenantRolesToUserResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateTenantRolesToUserResponseBody) SetRequestId(v string) *UpdateTenantRolesToUserResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateTenantRolesToUserResponseBody) Validate() error {
	return dara.Validate(s)
}

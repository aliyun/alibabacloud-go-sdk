// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTenantRolePolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *UpdateTenantRolePolicyResponseBody
	GetData() *string
	SetRequestId(v string) *UpdateTenantRolePolicyResponseBody
	GetRequestId() *string
}

type UpdateTenantRolePolicyResponseBody struct {
	// Returns success if the operation is successful.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The unique identifier of the API request. You can provide this identifier to troubleshoot API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateTenantRolePolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateTenantRolePolicyResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateTenantRolePolicyResponseBody) GetData() *string {
	return s.Data
}

func (s *UpdateTenantRolePolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateTenantRolePolicyResponseBody) SetData(v string) *UpdateTenantRolePolicyResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateTenantRolePolicyResponseBody) SetRequestId(v string) *UpdateTenantRolePolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateTenantRolePolicyResponseBody) Validate() error {
	return dara.Validate(s)
}

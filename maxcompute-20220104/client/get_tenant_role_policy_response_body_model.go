// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantRolePolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *GetTenantRolePolicyResponseBody
	GetData() *string
	SetRequestId(v string) *GetTenantRolePolicyResponseBody
	GetRequestId() *string
}

type GetTenantRolePolicyResponseBody struct {
	// The JSON string of the policy.
	//
	// example:
	//
	// {"Statement":[],"Version":"1"}
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The unique identifier of the API request. Provide this identifier when troubleshooting API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetTenantRolePolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTenantRolePolicyResponseBody) GoString() string {
	return s.String()
}

func (s *GetTenantRolePolicyResponseBody) GetData() *string {
	return s.Data
}

func (s *GetTenantRolePolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTenantRolePolicyResponseBody) SetData(v string) *GetTenantRolePolicyResponseBody {
	s.Data = &v
	return s
}

func (s *GetTenantRolePolicyResponseBody) SetRequestId(v string) *GetTenantRolePolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTenantRolePolicyResponseBody) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTenantRolePolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *UpdateTenantRolePolicyRequest
	GetBody() *string
	SetRegion(v string) *UpdateTenantRolePolicyRequest
	GetRegion() *string
	SetTenantId(v string) *UpdateTenantRolePolicyRequest
	GetTenantId() *string
}

type UpdateTenantRolePolicyRequest struct {
	// The JSON request body, which contains the policy field. The value is a JSON string of the policy.
	//
	// example:
	//
	// {"policy":"{\"Statement\":[],\"Version\":\"1\"}"}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The region ID. If omitted, the region of the current request is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The MaxCompute tenant ID. If omitted, the tenant to which the current caller belongs is used.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s UpdateTenantRolePolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTenantRolePolicyRequest) GoString() string {
	return s.String()
}

func (s *UpdateTenantRolePolicyRequest) GetBody() *string {
	return s.Body
}

func (s *UpdateTenantRolePolicyRequest) GetRegion() *string {
	return s.Region
}

func (s *UpdateTenantRolePolicyRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateTenantRolePolicyRequest) SetBody(v string) *UpdateTenantRolePolicyRequest {
	s.Body = &v
	return s
}

func (s *UpdateTenantRolePolicyRequest) SetRegion(v string) *UpdateTenantRolePolicyRequest {
	s.Region = &v
	return s
}

func (s *UpdateTenantRolePolicyRequest) SetTenantId(v string) *UpdateTenantRolePolicyRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateTenantRolePolicyRequest) Validate() error {
	return dara.Validate(s)
}

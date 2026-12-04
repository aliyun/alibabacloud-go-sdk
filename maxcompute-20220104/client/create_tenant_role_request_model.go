// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTenantRoleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *CreateTenantRoleRequest
	GetBody() *string
	SetRegion(v string) *CreateTenantRoleRequest
	GetRegion() *string
	SetTenantId(v string) *CreateTenantRoleRequest
	GetTenantId() *string
}

type CreateTenantRoleRequest struct {
	// The JSON request body. The name field specifies the name of the new tenant role, and the policy field specifies an optional JSON string for the policy.
	//
	// example:
	//
	// {"name":"example_reader"}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The region ID. If you do not specify this parameter, the region of the current request is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The ID of the MaxCompute tenant. If you do not specify this parameter, the tenant to which the current caller belongs is used.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CreateTenantRoleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateTenantRoleRequest) GoString() string {
	return s.String()
}

func (s *CreateTenantRoleRequest) GetBody() *string {
	return s.Body
}

func (s *CreateTenantRoleRequest) GetRegion() *string {
	return s.Region
}

func (s *CreateTenantRoleRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateTenantRoleRequest) SetBody(v string) *CreateTenantRoleRequest {
	s.Body = &v
	return s
}

func (s *CreateTenantRoleRequest) SetRegion(v string) *CreateTenantRoleRequest {
	s.Region = &v
	return s
}

func (s *CreateTenantRoleRequest) SetTenantId(v string) *CreateTenantRoleRequest {
	s.TenantId = &v
	return s
}

func (s *CreateTenantRoleRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantRolePolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegion(v string) *GetTenantRolePolicyRequest
	GetRegion() *string
	SetTenantId(v string) *GetTenantRolePolicyRequest
	GetTenantId() *string
}

type GetTenantRolePolicyRequest struct {
	// The region ID. If omitted, the region of the current request is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The MaxCompute tenant ID. If omitted, the tenant of the current caller is used.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetTenantRolePolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTenantRolePolicyRequest) GoString() string {
	return s.String()
}

func (s *GetTenantRolePolicyRequest) GetRegion() *string {
	return s.Region
}

func (s *GetTenantRolePolicyRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetTenantRolePolicyRequest) SetRegion(v string) *GetTenantRolePolicyRequest {
	s.Region = &v
	return s
}

func (s *GetTenantRolePolicyRequest) SetTenantId(v string) *GetTenantRolePolicyRequest {
	s.TenantId = &v
	return s
}

func (s *GetTenantRolePolicyRequest) Validate() error {
	return dara.Validate(s)
}

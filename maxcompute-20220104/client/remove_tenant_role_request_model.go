// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveTenantRoleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegion(v string) *RemoveTenantRoleRequest
	GetRegion() *string
	SetTenantId(v string) *RemoveTenantRoleRequest
	GetTenantId() *string
}

type RemoveTenantRoleRequest struct {
	// The region ID. If omitted, the region of the current request is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The ID of the MaxCompute tenant. If omitted, the tenant of the current caller is used.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RemoveTenantRoleRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveTenantRoleRequest) GoString() string {
	return s.String()
}

func (s *RemoveTenantRoleRequest) GetRegion() *string {
	return s.Region
}

func (s *RemoveTenantRoleRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RemoveTenantRoleRequest) SetRegion(v string) *RemoveTenantRoleRequest {
	s.Region = &v
	return s
}

func (s *RemoveTenantRoleRequest) SetTenantId(v string) *RemoveTenantRoleRequest {
	s.TenantId = &v
	return s
}

func (s *RemoveTenantRoleRequest) Validate() error {
	return dara.Validate(s)
}

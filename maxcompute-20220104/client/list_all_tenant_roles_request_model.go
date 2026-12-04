// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAllTenantRolesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegion(v string) *ListAllTenantRolesRequest
	GetRegion() *string
	SetTenantId(v string) *ListAllTenantRolesRequest
	GetTenantId() *string
}

type ListAllTenantRolesRequest struct {
	// The region ID. If you do not specify this parameter, the region of the current request is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The MaxCompute tenant ID. If you do not specify this parameter, the tenant to which the current caller belongs is used.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListAllTenantRolesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAllTenantRolesRequest) GoString() string {
	return s.String()
}

func (s *ListAllTenantRolesRequest) GetRegion() *string {
	return s.Region
}

func (s *ListAllTenantRolesRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListAllTenantRolesRequest) SetRegion(v string) *ListAllTenantRolesRequest {
	s.Region = &v
	return s
}

func (s *ListAllTenantRolesRequest) SetTenantId(v string) *ListAllTenantRolesRequest {
	s.TenantId = &v
	return s
}

func (s *ListAllTenantRolesRequest) Validate() error {
	return dara.Validate(s)
}

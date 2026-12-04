// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegion(v string) *GetTenantRequest
	GetRegion() *string
	SetTenantId(v string) *GetTenantRequest
	GetTenantId() *string
}

type GetTenantRequest struct {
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

func (s GetTenantRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTenantRequest) GoString() string {
	return s.String()
}

func (s *GetTenantRequest) GetRegion() *string {
	return s.Region
}

func (s *GetTenantRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetTenantRequest) SetRegion(v string) *GetTenantRequest {
	s.Region = &v
	return s
}

func (s *GetTenantRequest) SetTenantId(v string) *GetTenantRequest {
	s.TenantId = &v
	return s
}

func (s *GetTenantRequest) Validate() error {
	return dara.Validate(s)
}

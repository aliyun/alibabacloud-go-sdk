// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEffectivePlanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegion(v string) *GetEffectivePlanRequest
	GetRegion() *string
	SetTenantId(v string) *GetEffectivePlanRequest
	GetTenantId() *string
}

type GetEffectivePlanRequest struct {
	// The region where the MaxCompute quota resides. If omitted in the request, the region in the call context is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The MaxCompute tenant ID. If omitted in the request, the tenant in the call context is used.
	//
	// example:
	//
	// 123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetEffectivePlanRequest) String() string {
	return dara.Prettify(s)
}

func (s GetEffectivePlanRequest) GoString() string {
	return s.String()
}

func (s *GetEffectivePlanRequest) GetRegion() *string {
	return s.Region
}

func (s *GetEffectivePlanRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetEffectivePlanRequest) SetRegion(v string) *GetEffectivePlanRequest {
	s.Region = &v
	return s
}

func (s *GetEffectivePlanRequest) SetTenantId(v string) *GetEffectivePlanRequest {
	s.TenantId = &v
	return s
}

func (s *GetEffectivePlanRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantSettingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegion(v string) *GetTenantSettingRequest
	GetRegion() *string
	SetTenantId(v string) *GetTenantSettingRequest
	GetTenantId() *string
}

type GetTenantSettingRequest struct {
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

func (s GetTenantSettingRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTenantSettingRequest) GoString() string {
	return s.String()
}

func (s *GetTenantSettingRequest) GetRegion() *string {
	return s.Region
}

func (s *GetTenantSettingRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetTenantSettingRequest) SetRegion(v string) *GetTenantSettingRequest {
	s.Region = &v
	return s
}

func (s *GetTenantSettingRequest) SetTenantId(v string) *GetTenantSettingRequest {
	s.TenantId = &v
	return s
}

func (s *GetTenantSettingRequest) Validate() error {
	return dara.Validate(s)
}

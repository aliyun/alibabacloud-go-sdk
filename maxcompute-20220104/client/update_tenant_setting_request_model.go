// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTenantSettingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIsOpen(v bool) *UpdateTenantSettingRequest
	GetIsOpen() *bool
	SetRegion(v string) *UpdateTenantSettingRequest
	GetRegion() *string
	SetTenantId(v string) *UpdateTenantSettingRequest
	GetTenantId() *string
}

type UpdateTenantSettingRequest struct {
	// Specifies whether to enable the setting. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// This parameter is required.
	IsOpen *bool `json:"isOpen,omitempty" xml:"isOpen,omitempty"`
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

func (s UpdateTenantSettingRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTenantSettingRequest) GoString() string {
	return s.String()
}

func (s *UpdateTenantSettingRequest) GetIsOpen() *bool {
	return s.IsOpen
}

func (s *UpdateTenantSettingRequest) GetRegion() *string {
	return s.Region
}

func (s *UpdateTenantSettingRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateTenantSettingRequest) SetIsOpen(v bool) *UpdateTenantSettingRequest {
	s.IsOpen = &v
	return s
}

func (s *UpdateTenantSettingRequest) SetRegion(v string) *UpdateTenantSettingRequest {
	s.Region = &v
	return s
}

func (s *UpdateTenantSettingRequest) SetTenantId(v string) *UpdateTenantSettingRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateTenantSettingRequest) Validate() error {
	return dara.Validate(s)
}

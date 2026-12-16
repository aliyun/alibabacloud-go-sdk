// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAutoFixConfigStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfigId(v string) *UpdateAutoFixConfigStatusRequest
	GetConfigId() *string
	SetEnable(v int32) *UpdateAutoFixConfigStatusRequest
	GetEnable() *int32
}

type UpdateAutoFixConfigStatusRequest struct {
	// The resource ID (UUID string) of the automatic fix configuration. You can obtain this ID from the return value after a successful call to AddOrUpdateAutoFixConfig. If the configuration does not exist, the configNotExist error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// b3a1f8e2-6c4d-4e5f-9a8b-1c2d3e4f****
	ConfigId *string `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
	// Specifies whether to enable the automatic fix configuration. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Enable *int32 `json:"Enable,omitempty" xml:"Enable,omitempty"`
}

func (s UpdateAutoFixConfigStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAutoFixConfigStatusRequest) GoString() string {
	return s.String()
}

func (s *UpdateAutoFixConfigStatusRequest) GetConfigId() *string {
	return s.ConfigId
}

func (s *UpdateAutoFixConfigStatusRequest) GetEnable() *int32 {
	return s.Enable
}

func (s *UpdateAutoFixConfigStatusRequest) SetConfigId(v string) *UpdateAutoFixConfigStatusRequest {
	s.ConfigId = &v
	return s
}

func (s *UpdateAutoFixConfigStatusRequest) SetEnable(v int32) *UpdateAutoFixConfigStatusRequest {
	s.Enable = &v
	return s
}

func (s *UpdateAutoFixConfigStatusRequest) Validate() error {
	return dara.Validate(s)
}

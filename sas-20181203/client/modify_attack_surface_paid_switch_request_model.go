// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAttackSurfacePaidSwitchRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *ModifyAttackSurfacePaidSwitchRequest
	GetInstanceId() *string
	SetTotalSwitch(v int32) *ModifyAttackSurfacePaidSwitchRequest
	GetTotalSwitch() *int32
}

type ModifyAttackSurfacePaidSwitchRequest struct {
	// The ID of the Attack Surface Management (ASM) instance. Subscription instances (with the as- or asm- prefix) and pay-as-you-go instances (with the asm-postpaid- prefix) are supported. The system automatically routes requests based on the prefix.
	//
	// > You can call the GetAttackSurfaceConfig operation to query the instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// asm-inst-001
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The master switch for elastic metering. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// The switch is enabled only when the value is set to 1. Any other value is processed as 0 (Disabled).
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	TotalSwitch *int32 `json:"TotalSwitch,omitempty" xml:"TotalSwitch,omitempty"`
}

func (s ModifyAttackSurfacePaidSwitchRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAttackSurfacePaidSwitchRequest) GoString() string {
	return s.String()
}

func (s *ModifyAttackSurfacePaidSwitchRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyAttackSurfacePaidSwitchRequest) GetTotalSwitch() *int32 {
	return s.TotalSwitch
}

func (s *ModifyAttackSurfacePaidSwitchRequest) SetInstanceId(v string) *ModifyAttackSurfacePaidSwitchRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyAttackSurfacePaidSwitchRequest) SetTotalSwitch(v int32) *ModifyAttackSurfacePaidSwitchRequest {
	s.TotalSwitch = &v
	return s
}

func (s *ModifyAttackSurfacePaidSwitchRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyHybridPaidModuleSwitchRequest interface {
	dara.Model
	String() string
	GoString() string
	SetHybridSwitch(v int32) *ModifyHybridPaidModuleSwitchRequest
	GetHybridSwitch() *int32
	SetInstanceId(v string) *ModifyHybridPaidModuleSwitchRequest
	GetInstanceId() *string
}

type ModifyHybridPaidModuleSwitchRequest struct {
	// The switch for the hybrid billing feature. Valid values:
	//
	// **0**: Disabled.
	//
	// **1**: Enabled.
	//
	// example:
	//
	// 1
	HybridSwitch *int32 `json:"HybridSwitch,omitempty" xml:"HybridSwitch,omitempty"`
	// The hybrid billing instance ID.
	//
	// >You can invoke the DescribeVersionConfig operation to obtain this parameter.
	//
	// example:
	//
	// sas-b5***
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s ModifyHybridPaidModuleSwitchRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyHybridPaidModuleSwitchRequest) GoString() string {
	return s.String()
}

func (s *ModifyHybridPaidModuleSwitchRequest) GetHybridSwitch() *int32 {
	return s.HybridSwitch
}

func (s *ModifyHybridPaidModuleSwitchRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyHybridPaidModuleSwitchRequest) SetHybridSwitch(v int32) *ModifyHybridPaidModuleSwitchRequest {
	s.HybridSwitch = &v
	return s
}

func (s *ModifyHybridPaidModuleSwitchRequest) SetInstanceId(v string) *ModifyHybridPaidModuleSwitchRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyHybridPaidModuleSwitchRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyScheduledScalingRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnable(v bool) *ModifyScheduledScalingRuleRequest
	GetEnable() *bool
	SetInstanceId(v string) *ModifyScheduledScalingRuleRequest
	GetInstanceId() *string
	SetRegionId(v string) *ModifyScheduledScalingRuleRequest
	GetRegionId() *string
	SetRuleName(v string) *ModifyScheduledScalingRuleRequest
	GetRuleName() *string
}

type ModifyScheduledScalingRuleRequest struct {
	// Specifies whether to enable or disable the scheduled task policy. Valid values:
	//
	// - **true**: enables the policy.
	//
	// - **false**: disables the policy.
	//
	// > For a one-time scheduled policy, the start time must be at least 30 minutes later than the current time to enable the policy.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Enable *bool `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// alikafka_serverless-cn-vxxxxxxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region ID of the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The policy name.
	//
	// This parameter is required.
	//
	// example:
	//
	// contact-id
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
}

func (s ModifyScheduledScalingRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyScheduledScalingRuleRequest) GoString() string {
	return s.String()
}

func (s *ModifyScheduledScalingRuleRequest) GetEnable() *bool {
	return s.Enable
}

func (s *ModifyScheduledScalingRuleRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyScheduledScalingRuleRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyScheduledScalingRuleRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *ModifyScheduledScalingRuleRequest) SetEnable(v bool) *ModifyScheduledScalingRuleRequest {
	s.Enable = &v
	return s
}

func (s *ModifyScheduledScalingRuleRequest) SetInstanceId(v string) *ModifyScheduledScalingRuleRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyScheduledScalingRuleRequest) SetRegionId(v string) *ModifyScheduledScalingRuleRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyScheduledScalingRuleRequest) SetRuleName(v string) *ModifyScheduledScalingRuleRequest {
	s.RuleName = &v
	return s
}

func (s *ModifyScheduledScalingRuleRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyContainerDefenseRuleSwitchRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ModifyContainerDefenseRuleSwitchRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleIds(v []*int64) *ModifyContainerDefenseRuleSwitchRequest
	GetRuleIds() []*int64
	SetRuleSwitch(v int32) *ModifyContainerDefenseRuleSwitchRequest
	GetRuleSwitch() *int32
}

type ModifyContainerDefenseRuleSwitchRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of IDs of the rules to be modified.
	RuleIds []*int64 `json:"RuleIds,omitempty" xml:"RuleIds,omitempty" type:"Repeated"`
	// The switch status of the rule. Valid values:
	//
	// - **1**: Enabled.
	//
	// - **0**: Disabled.
	//
	// example:
	//
	// 0
	RuleSwitch *int32 `json:"RuleSwitch,omitempty" xml:"RuleSwitch,omitempty"`
}

func (s ModifyContainerDefenseRuleSwitchRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyContainerDefenseRuleSwitchRequest) GoString() string {
	return s.String()
}

func (s *ModifyContainerDefenseRuleSwitchRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyContainerDefenseRuleSwitchRequest) GetRuleIds() []*int64 {
	return s.RuleIds
}

func (s *ModifyContainerDefenseRuleSwitchRequest) GetRuleSwitch() *int32 {
	return s.RuleSwitch
}

func (s *ModifyContainerDefenseRuleSwitchRequest) SetResourceDirectoryAccountId(v int64) *ModifyContainerDefenseRuleSwitchRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyContainerDefenseRuleSwitchRequest) SetRuleIds(v []*int64) *ModifyContainerDefenseRuleSwitchRequest {
	s.RuleIds = v
	return s
}

func (s *ModifyContainerDefenseRuleSwitchRequest) SetRuleSwitch(v int32) *ModifyContainerDefenseRuleSwitchRequest {
	s.RuleSwitch = &v
	return s
}

func (s *ModifyContainerDefenseRuleSwitchRequest) Validate() error {
	return dara.Validate(s)
}

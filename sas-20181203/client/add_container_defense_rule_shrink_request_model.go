// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddContainerDefenseRuleShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *AddContainerDefenseRuleShrinkRequest
	GetDescription() *string
	SetResourceDirectoryAccountId(v int64) *AddContainerDefenseRuleShrinkRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleAction(v int32) *AddContainerDefenseRuleShrinkRequest
	GetRuleAction() *int32
	SetRuleId(v int64) *AddContainerDefenseRuleShrinkRequest
	GetRuleId() *int64
	SetRuleName(v string) *AddContainerDefenseRuleShrinkRequest
	GetRuleName() *string
	SetRuleSwitch(v int32) *AddContainerDefenseRuleShrinkRequest
	GetRuleSwitch() *int32
	SetRuleType(v int32) *AddContainerDefenseRuleShrinkRequest
	GetRuleType() *int32
	SetScope(v []*AddContainerDefenseRuleShrinkRequestScope) *AddContainerDefenseRuleShrinkRequest
	GetScope() []*AddContainerDefenseRuleShrinkRequestScope
	SetWhitelistShrink(v string) *AddContainerDefenseRuleShrinkRequest
	GetWhitelistShrink() *string
}

type AddContainerDefenseRuleShrinkRequest struct {
	// The description of the rule.
	//
	// example:
	//
	// test-proc-defense
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud accounts).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The action to perform when the rule is matched. Valid values:
	//
	// - **1**: Alert.
	//
	// - **2**: Block.
	//
	// example:
	//
	// 1
	RuleAction *int32 `json:"RuleAction,omitempty" xml:"RuleAction,omitempty"`
	// The ID of the rule. You do not need to specify this parameter when creating a rule.
	//
	// example:
	//
	// 500018
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The name of the rule.
	//
	// example:
	//
	// auto-test-rule-lt9umq
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// Specifies whether to enable the rule. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 1
	RuleSwitch *int32 `json:"RuleSwitch,omitempty" xml:"RuleSwitch,omitempty"`
	// The type of the rule. Valid values:
	//
	// - 2: Custom rule
	//
	// 	Notice: Only the value 2 is supported.
	//
	// example:
	//
	// 2
	RuleType *int32 `json:"RuleType,omitempty" xml:"RuleType,omitempty"`
	// The scope. This parameter is required. You must specify at least one scope entry, such as Scope.1.AllNamespace=1, which indicates that the rule applies to all namespaces. If this parameter is not specified, the API returns a 400 error.
	Scope []*AddContainerDefenseRuleShrinkRequestScope `json:"Scope,omitempty" xml:"Scope,omitempty" type:"Repeated"`
	// The whitelist.
	WhitelistShrink *string `json:"Whitelist,omitempty" xml:"Whitelist,omitempty"`
}

func (s AddContainerDefenseRuleShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s AddContainerDefenseRuleShrinkRequest) GoString() string {
	return s.String()
}

func (s *AddContainerDefenseRuleShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *AddContainerDefenseRuleShrinkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *AddContainerDefenseRuleShrinkRequest) GetRuleAction() *int32 {
	return s.RuleAction
}

func (s *AddContainerDefenseRuleShrinkRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *AddContainerDefenseRuleShrinkRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *AddContainerDefenseRuleShrinkRequest) GetRuleSwitch() *int32 {
	return s.RuleSwitch
}

func (s *AddContainerDefenseRuleShrinkRequest) GetRuleType() *int32 {
	return s.RuleType
}

func (s *AddContainerDefenseRuleShrinkRequest) GetScope() []*AddContainerDefenseRuleShrinkRequestScope {
	return s.Scope
}

func (s *AddContainerDefenseRuleShrinkRequest) GetWhitelistShrink() *string {
	return s.WhitelistShrink
}

func (s *AddContainerDefenseRuleShrinkRequest) SetDescription(v string) *AddContainerDefenseRuleShrinkRequest {
	s.Description = &v
	return s
}

func (s *AddContainerDefenseRuleShrinkRequest) SetResourceDirectoryAccountId(v int64) *AddContainerDefenseRuleShrinkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *AddContainerDefenseRuleShrinkRequest) SetRuleAction(v int32) *AddContainerDefenseRuleShrinkRequest {
	s.RuleAction = &v
	return s
}

func (s *AddContainerDefenseRuleShrinkRequest) SetRuleId(v int64) *AddContainerDefenseRuleShrinkRequest {
	s.RuleId = &v
	return s
}

func (s *AddContainerDefenseRuleShrinkRequest) SetRuleName(v string) *AddContainerDefenseRuleShrinkRequest {
	s.RuleName = &v
	return s
}

func (s *AddContainerDefenseRuleShrinkRequest) SetRuleSwitch(v int32) *AddContainerDefenseRuleShrinkRequest {
	s.RuleSwitch = &v
	return s
}

func (s *AddContainerDefenseRuleShrinkRequest) SetRuleType(v int32) *AddContainerDefenseRuleShrinkRequest {
	s.RuleType = &v
	return s
}

func (s *AddContainerDefenseRuleShrinkRequest) SetScope(v []*AddContainerDefenseRuleShrinkRequestScope) *AddContainerDefenseRuleShrinkRequest {
	s.Scope = v
	return s
}

func (s *AddContainerDefenseRuleShrinkRequest) SetWhitelistShrink(v string) *AddContainerDefenseRuleShrinkRequest {
	s.WhitelistShrink = &v
	return s
}

func (s *AddContainerDefenseRuleShrinkRequest) Validate() error {
	if s.Scope != nil {
		for _, item := range s.Scope {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AddContainerDefenseRuleShrinkRequestScope struct {
	// Specifies whether to include all namespaces. Valid values:
	//
	// - **0**: Specify the namespaces to include by using the Namespaces parameter.
	//
	// - **1**: Include all namespaces.
	//
	// example:
	//
	// 0
	AllNamespace *int32 `json:"AllNamespace,omitempty" xml:"AllNamespace,omitempty"`
	// The ID of the cluster.
	//
	// > You can call the [DescribeGroupedContainerInstances](https://help.aliyun.com/document_detail/182997.html) operation to query this parameter.
	//
	// example:
	//
	// 8e2***75b
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The list of namespaces to include.
	Namespaces []*string `json:"Namespaces,omitempty" xml:"Namespaces,omitempty" type:"Repeated"`
}

func (s AddContainerDefenseRuleShrinkRequestScope) String() string {
	return dara.Prettify(s)
}

func (s AddContainerDefenseRuleShrinkRequestScope) GoString() string {
	return s.String()
}

func (s *AddContainerDefenseRuleShrinkRequestScope) GetAllNamespace() *int32 {
	return s.AllNamespace
}

func (s *AddContainerDefenseRuleShrinkRequestScope) GetClusterId() *string {
	return s.ClusterId
}

func (s *AddContainerDefenseRuleShrinkRequestScope) GetNamespaces() []*string {
	return s.Namespaces
}

func (s *AddContainerDefenseRuleShrinkRequestScope) SetAllNamespace(v int32) *AddContainerDefenseRuleShrinkRequestScope {
	s.AllNamespace = &v
	return s
}

func (s *AddContainerDefenseRuleShrinkRequestScope) SetClusterId(v string) *AddContainerDefenseRuleShrinkRequestScope {
	s.ClusterId = &v
	return s
}

func (s *AddContainerDefenseRuleShrinkRequestScope) SetNamespaces(v []*string) *AddContainerDefenseRuleShrinkRequestScope {
	s.Namespaces = v
	return s
}

func (s *AddContainerDefenseRuleShrinkRequestScope) Validate() error {
	return dara.Validate(s)
}

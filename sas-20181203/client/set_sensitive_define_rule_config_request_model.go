// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetSensitiveDefineRuleConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfig(v string) *SetSensitiveDefineRuleConfigRequest
	GetConfig() *string
	SetEnableNewRule(v int32) *SetSensitiveDefineRuleConfigRequest
	GetEnableNewRule() *int32
	SetResourceDirectoryAccountId(v int64) *SetSensitiveDefineRuleConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetSource(v string) *SetSensitiveDefineRuleConfigRequest
	GetSource() *string
}

type SetSensitiveDefineRuleConfigRequest struct {
	// The custom rule configuration. The key can be set to the following values:
	//
	// - **classKey**: the keyword of the check item category.
	//
	// - **ruleList**: the keyword of the rule.
	//
	// example:
	//
	// [{\"classKey\": \"password\", \"ruleList\": [\"huaweicloud_ak\", \"ak_leak\"]}]
	Config *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// Specifies whether to enable automatic checks for new rules. This parameter takes effect only for agentless checks. Valid values:
	//
	// - **0**: disabled.
	//
	// - **1**: enabled.
	//
	// example:
	//
	// 1
	EnableNewRule *int32 `json:"EnableNewRule,omitempty" xml:"EnableNewRule,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source of the sensitive file check item. Valid values:
	//
	// - **image**: image.
	//
	// - **agentless**: agentless.
	//
	// example:
	//
	// agentless
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
}

func (s SetSensitiveDefineRuleConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s SetSensitiveDefineRuleConfigRequest) GoString() string {
	return s.String()
}

func (s *SetSensitiveDefineRuleConfigRequest) GetConfig() *string {
	return s.Config
}

func (s *SetSensitiveDefineRuleConfigRequest) GetEnableNewRule() *int32 {
	return s.EnableNewRule
}

func (s *SetSensitiveDefineRuleConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *SetSensitiveDefineRuleConfigRequest) GetSource() *string {
	return s.Source
}

func (s *SetSensitiveDefineRuleConfigRequest) SetConfig(v string) *SetSensitiveDefineRuleConfigRequest {
	s.Config = &v
	return s
}

func (s *SetSensitiveDefineRuleConfigRequest) SetEnableNewRule(v int32) *SetSensitiveDefineRuleConfigRequest {
	s.EnableNewRule = &v
	return s
}

func (s *SetSensitiveDefineRuleConfigRequest) SetResourceDirectoryAccountId(v int64) *SetSensitiveDefineRuleConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *SetSensitiveDefineRuleConfigRequest) SetSource(v string) *SetSensitiveDefineRuleConfigRequest {
	s.Source = &v
	return s
}

func (s *SetSensitiveDefineRuleConfigRequest) Validate() error {
	return dara.Validate(s)
}

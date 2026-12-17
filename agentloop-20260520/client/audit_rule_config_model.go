// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAuditRuleConfig interface {
	dara.Model
	String() string
	GoString() string
	SetEnabled(v bool) *AuditRuleConfig
	GetEnabled() *bool
	SetId(v string) *AuditRuleConfig
	GetId() *string
	SetName(v string) *AuditRuleConfig
	GetName() *string
	SetRevision(v int64) *AuditRuleConfig
	GetRevision() *int64
	SetRuleGroup(v string) *AuditRuleConfig
	GetRuleGroup() *string
	SetRuleJson(v map[string]interface{}) *AuditRuleConfig
	GetRuleJson() map[string]interface{}
	SetRuleKind(v string) *AuditRuleConfig
	GetRuleKind() *string
}

type AuditRuleConfig struct {
	// Specifies whether the entire policy is enabled. When disabled, the specific configuration is retained.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The unique and stable business identifier within the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// instruction_risk_detection
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The display name, which must be 1 to 80 characters in length. The names of built-in policies are provided by the folder.
	//
	// This parameter is required.
	//
	// example:
	//
	// Command risk detection
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The version number maintained by the server. The value is 0 for unsaved built-in policies.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
	// The display group of the policy.
	//
	// This parameter is required.
	//
	// example:
	//
	// InstructionSecurity
	RuleGroup *string `json:"ruleGroup,omitempty" xml:"ruleGroup,omitempty"`
	// The open JSON object. Member names, nested structures, and business validations are defined by the corresponding policy module, and the API transmits them based on the original hierarchy.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"sources":["user_input","tool_result"]}
	RuleJson map[string]interface{} `json:"ruleJson,omitempty" xml:"ruleJson,omitempty"`
	// The policy type returned by the server. Valid values: builtIn: built-in policy, custom: custom policy.
	//
	// This parameter is required.
	//
	// example:
	//
	// builtIn
	RuleKind *string `json:"ruleKind,omitempty" xml:"ruleKind,omitempty"`
}

func (s AuditRuleConfig) String() string {
	return dara.Prettify(s)
}

func (s AuditRuleConfig) GoString() string {
	return s.String()
}

func (s *AuditRuleConfig) GetEnabled() *bool {
	return s.Enabled
}

func (s *AuditRuleConfig) GetId() *string {
	return s.Id
}

func (s *AuditRuleConfig) GetName() *string {
	return s.Name
}

func (s *AuditRuleConfig) GetRevision() *int64 {
	return s.Revision
}

func (s *AuditRuleConfig) GetRuleGroup() *string {
	return s.RuleGroup
}

func (s *AuditRuleConfig) GetRuleJson() map[string]interface{} {
	return s.RuleJson
}

func (s *AuditRuleConfig) GetRuleKind() *string {
	return s.RuleKind
}

func (s *AuditRuleConfig) SetEnabled(v bool) *AuditRuleConfig {
	s.Enabled = &v
	return s
}

func (s *AuditRuleConfig) SetId(v string) *AuditRuleConfig {
	s.Id = &v
	return s
}

func (s *AuditRuleConfig) SetName(v string) *AuditRuleConfig {
	s.Name = &v
	return s
}

func (s *AuditRuleConfig) SetRevision(v int64) *AuditRuleConfig {
	s.Revision = &v
	return s
}

func (s *AuditRuleConfig) SetRuleGroup(v string) *AuditRuleConfig {
	s.RuleGroup = &v
	return s
}

func (s *AuditRuleConfig) SetRuleJson(v map[string]interface{}) *AuditRuleConfig {
	s.RuleJson = v
	return s
}

func (s *AuditRuleConfig) SetRuleKind(v string) *AuditRuleConfig {
	s.RuleKind = &v
	return s
}

func (s *AuditRuleConfig) Validate() error {
	return dara.Validate(s)
}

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
	// 整条规则的总开关。关闭时保留专属配置。
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// 空间内唯一且稳定的业务标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// instruction_risk_detection
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// 展示名称，长度为 1～80 个字符。内置规则名称由目录提供。
	//
	// This parameter is required.
	//
	// example:
	//
	// 指令风险检测
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 服务端维护的版本号，尚未保存的内置规则为 0。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
	// 规则的展示分组。
	//
	// This parameter is required.
	//
	// example:
	//
	// InstructionSecurity
	RuleGroup *string `json:"ruleGroup,omitempty" xml:"ruleGroup,omitempty"`
	// 开放的 JSON 对象。成员名、嵌套结构和业务校验由对应规则模块定义，接口按原有层级传递。
	//
	// This parameter is required.
	//
	// example:
	//
	// {"sources":["user_input","tool_result"]}
	RuleJson map[string]interface{} `json:"ruleJson,omitempty" xml:"ruleJson,omitempty"`
	// 由服务端返回。builtIn 为内置规则，custom 为自定义规则。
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

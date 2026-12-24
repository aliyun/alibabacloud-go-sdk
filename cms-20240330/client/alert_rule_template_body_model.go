// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertRuleTemplateBody interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *AlertRuleTemplateBody
	GetDescription() *string
	SetLabels(v string) *AlertRuleTemplateBody
	GetLabels() *string
	SetRuleConfigs(v string) *AlertRuleTemplateBody
	GetRuleConfigs() *string
	SetScenes(v string) *AlertRuleTemplateBody
	GetScenes() *string
	SetSchemaVersion(v string) *AlertRuleTemplateBody
	GetSchemaVersion() *string
	SetStatus(v int32) *AlertRuleTemplateBody
	GetStatus() *int32
	SetTemplateName(v string) *AlertRuleTemplateBody
	GetTemplateName() *string
}

type AlertRuleTemplateBody struct {
	// 模板描述
	//
	// example:
	//
	// CPU 使用率持续高于 80% 的告警模板
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// 业务级 key-value 标签，JSON 对象字符串，如 {"env":"prod"}，缺省为空对象；空串等价于不传
	//
	// example:
	//
	// {"env":"prod"}
	Labels *string `json:"labels,omitempty" xml:"labels,omitempty"`
	// 规则配置，v2 wire JSON 对象字符串，顶层必须包含 datasourceConfig
	//
	// example:
	//
	// {"datasourceConfig":{"type":"PROMETHEUS","regionId":"cn-hangzhou"},"queryConfig":{"type":"PROMQL_QUERY","expr":"up == 0"}}
	RuleConfigs *string `json:"ruleConfigs,omitempty" xml:"ruleConfigs,omitempty"`
	// 场景标签，JSON 数组字符串，如 ["Runbook"]，缺省为空数组；空串等价于不传
	//
	// example:
	//
	// ["Runbook"]
	Scenes *string `json:"scenes,omitempty" xml:"scenes,omitempty"`
	// 模板 schema 版本，缺省为 v2；v1 已被后端拒绝
	//
	// example:
	//
	// v2
	SchemaVersion *string `json:"schemaVersion,omitempty" xml:"schemaVersion,omitempty"`
	// 模板启用状态：1 启用，0 禁用；缺省为 1
	//
	// example:
	//
	// 1
	Status *int32 `json:"status,omitempty" xml:"status,omitempty"`
	// 模板名称
	//
	// example:
	//
	// prod-cpu-high-template
	TemplateName *string `json:"templateName,omitempty" xml:"templateName,omitempty"`
}

func (s AlertRuleTemplateBody) String() string {
	return dara.Prettify(s)
}

func (s AlertRuleTemplateBody) GoString() string {
	return s.String()
}

func (s *AlertRuleTemplateBody) GetDescription() *string {
	return s.Description
}

func (s *AlertRuleTemplateBody) GetLabels() *string {
	return s.Labels
}

func (s *AlertRuleTemplateBody) GetRuleConfigs() *string {
	return s.RuleConfigs
}

func (s *AlertRuleTemplateBody) GetScenes() *string {
	return s.Scenes
}

func (s *AlertRuleTemplateBody) GetSchemaVersion() *string {
	return s.SchemaVersion
}

func (s *AlertRuleTemplateBody) GetStatus() *int32 {
	return s.Status
}

func (s *AlertRuleTemplateBody) GetTemplateName() *string {
	return s.TemplateName
}

func (s *AlertRuleTemplateBody) SetDescription(v string) *AlertRuleTemplateBody {
	s.Description = &v
	return s
}

func (s *AlertRuleTemplateBody) SetLabels(v string) *AlertRuleTemplateBody {
	s.Labels = &v
	return s
}

func (s *AlertRuleTemplateBody) SetRuleConfigs(v string) *AlertRuleTemplateBody {
	s.RuleConfigs = &v
	return s
}

func (s *AlertRuleTemplateBody) SetScenes(v string) *AlertRuleTemplateBody {
	s.Scenes = &v
	return s
}

func (s *AlertRuleTemplateBody) SetSchemaVersion(v string) *AlertRuleTemplateBody {
	s.SchemaVersion = &v
	return s
}

func (s *AlertRuleTemplateBody) SetStatus(v int32) *AlertRuleTemplateBody {
	s.Status = &v
	return s
}

func (s *AlertRuleTemplateBody) SetTemplateName(v string) *AlertRuleTemplateBody {
	s.TemplateName = &v
	return s
}

func (s *AlertRuleTemplateBody) Validate() error {
	return dara.Validate(s)
}

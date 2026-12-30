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
	SetResourceGroupId(v string) *AlertRuleTemplateBody
	GetResourceGroupId() *string
	SetRuleConfigs(v string) *AlertRuleTemplateBody
	GetRuleConfigs() *string
	SetScenes(v string) *AlertRuleTemplateBody
	GetScenes() *string
	SetSchemaVersion(v string) *AlertRuleTemplateBody
	GetSchemaVersion() *string
	SetStatus(v int32) *AlertRuleTemplateBody
	GetStatus() *int32
	SetTags(v []*Tag) *AlertRuleTemplateBody
	GetTags() []*Tag
	SetTemplateName(v string) *AlertRuleTemplateBody
	GetTemplateName() *string
}

type AlertRuleTemplateBody struct {
	// The template description.
	//
	// example:
	//
	// Alert template for CPU usage consistently exceeding 80%
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Business-level key-value labels, represented as a JSON object string, such as {"env":"prod"}. The default value is an empty object. An empty string is equivalent to not passing this parameter.
	//
	// example:
	//
	// {"env":"prod"}
	Labels *string `json:"labels,omitempty" xml:"labels,omitempty"`
	// Supported only for custom v2 templates. You can specify a resource group when creating a template, which must be confirmed through pre-authentication. If omitted, it is determined by pre-checks. When updating an existing template, you can only omit this parameter or pass the original resource group. To migrate a resource group, use ChangeResourceGroup. You cannot set or modify the resource group through labels.
	//
	// example:
	//
	// rg-example
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The rule configuration, represented as a v2 wire JSON object string. The top level must contain datasourceConfig.
	//
	// example:
	//
	// {"datasourceConfig":{"type":"PROMETHEUS","regionId":"cn-hangzhou"},"queryConfig":{"type":"PROMQL_QUERY","expr":"up == 0"}}
	RuleConfigs *string `json:"ruleConfigs,omitempty" xml:"ruleConfigs,omitempty"`
	// Scenario tags, represented as a JSON array string, such as ["Runbook"]. The default value is an empty array. An empty string is equivalent to not passing this parameter.
	//
	// example:
	//
	// ["Runbook"]
	Scenes *string `json:"scenes,omitempty" xml:"scenes,omitempty"`
	// The schema version of the template. The default value is v2. v1 is rejected by the backend.
	//
	// example:
	//
	// v2
	SchemaVersion *string `json:"schemaVersion,omitempty" xml:"schemaVersion,omitempty"`
	// The enabling status of the template. Valid values:
	//
	// - 1: Enabled.
	//
	// - 0: Disabled.
	//
	// Default value: 1.
	//
	// example:
	//
	// 1
	Status *int32 `json:"status,omitempty" xml:"status,omitempty"`
	// Supported only for custom v2 templates. If omitted, user tags are not additionally replaced. An empty array clears user tags. A non-empty array replaces the entire set of user tags. If a key has different values in tags and labels, a parameter error is returned. A maximum of 20 tags are allowed. The key and value can be up to 64 characters in length. The key cannot be empty, duplicate, start with an underscore (_), or be acs:rm:rgId. Internal tags and resource group fields are not returned as user tags.
	//
	// example:
	//
	// [{"key":"env","value":"prod"}]
	Tags []*Tag `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// The template name.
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

func (s *AlertRuleTemplateBody) GetResourceGroupId() *string {
	return s.ResourceGroupId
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

func (s *AlertRuleTemplateBody) GetTags() []*Tag {
	return s.Tags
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

func (s *AlertRuleTemplateBody) SetResourceGroupId(v string) *AlertRuleTemplateBody {
	s.ResourceGroupId = &v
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

func (s *AlertRuleTemplateBody) SetTags(v []*Tag) *AlertRuleTemplateBody {
	s.Tags = v
	return s
}

func (s *AlertRuleTemplateBody) SetTemplateName(v string) *AlertRuleTemplateBody {
	s.TemplateName = &v
	return s
}

func (s *AlertRuleTemplateBody) Validate() error {
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

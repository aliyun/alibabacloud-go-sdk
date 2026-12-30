// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAlertRuleTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *CreateAlertRuleTemplateRequest
	GetBody() *string
	SetLang(v string) *CreateAlertRuleTemplateRequest
	GetLang() *string
	SetTemplateBody(v *AlertRuleTemplateBody) *CreateAlertRuleTemplateRequest
	GetTemplateBody() *AlertRuleTemplateBody
}

type CreateAlertRuleTemplateRequest struct {
	// The flat request body.
	//
	// example:
	//
	// {"templateName":"prometheus-target-down","schemaVersion":"v2","ruleConfigs":"{\"datasourceConfig\":{\"type\":\"PROMETHEUS\",\"regionId\":\"cn-hangzhou\"},\"queryConfig\":{\"type\":\"PROMETHEUS_SINGLE_QUERY\",\"expr\":\"up == 0\"}}"}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The business source (monitoring type). Valid values:
	//
	// - CI: CloudInsight.
	//
	// - CMS_ENT: Hybrid Cloud Monitoring.
	//
	// example:
	//
	// CMS_ENT
	Lang *string `json:"lang,omitempty" xml:"lang,omitempty"`
	// The structured request body.
	TemplateBody *AlertRuleTemplateBody `json:"templateBody,omitempty" xml:"templateBody,omitempty"`
}

func (s CreateAlertRuleTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAlertRuleTemplateRequest) GoString() string {
	return s.String()
}

func (s *CreateAlertRuleTemplateRequest) GetBody() *string {
	return s.Body
}

func (s *CreateAlertRuleTemplateRequest) GetLang() *string {
	return s.Lang
}

func (s *CreateAlertRuleTemplateRequest) GetTemplateBody() *AlertRuleTemplateBody {
	return s.TemplateBody
}

func (s *CreateAlertRuleTemplateRequest) SetBody(v string) *CreateAlertRuleTemplateRequest {
	s.Body = &v
	return s
}

func (s *CreateAlertRuleTemplateRequest) SetLang(v string) *CreateAlertRuleTemplateRequest {
	s.Lang = &v
	return s
}

func (s *CreateAlertRuleTemplateRequest) SetTemplateBody(v *AlertRuleTemplateBody) *CreateAlertRuleTemplateRequest {
	s.TemplateBody = v
	return s
}

func (s *CreateAlertRuleTemplateRequest) Validate() error {
	if s.TemplateBody != nil {
		if err := s.TemplateBody.Validate(); err != nil {
			return err
		}
	}
	return nil
}

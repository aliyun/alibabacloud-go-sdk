// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertRuleTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *UpdateAlertRuleTemplateRequest
	GetBody() *string
	SetLang(v string) *UpdateAlertRuleTemplateRequest
	GetLang() *string
	SetTemplateBody(v *AlertRuleTemplateBody) *UpdateAlertRuleTemplateRequest
	GetTemplateBody() *AlertRuleTemplateBody
	SetUuid(v string) *UpdateAlertRuleTemplateRequest
	GetUuid() *string
}

type UpdateAlertRuleTemplateRequest struct {
	// The flat request body.
	//
	// example:
	//
	// {"uuid":"template-fe802a16-663a-4d63-bade-2b2a9908f2f7","description":"CPU usage alert template description"}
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
	// The unique identifier of the custom alert rule template to update. If uuid is also provided in the request body, the value of this query parameter takes precedence.
	//
	// example:
	//
	// template-fe802a16-663a-4d63-bade-2b2a9908f2f7
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s UpdateAlertRuleTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertRuleTemplateRequest) GoString() string {
	return s.String()
}

func (s *UpdateAlertRuleTemplateRequest) GetBody() *string {
	return s.Body
}

func (s *UpdateAlertRuleTemplateRequest) GetLang() *string {
	return s.Lang
}

func (s *UpdateAlertRuleTemplateRequest) GetTemplateBody() *AlertRuleTemplateBody {
	return s.TemplateBody
}

func (s *UpdateAlertRuleTemplateRequest) GetUuid() *string {
	return s.Uuid
}

func (s *UpdateAlertRuleTemplateRequest) SetBody(v string) *UpdateAlertRuleTemplateRequest {
	s.Body = &v
	return s
}

func (s *UpdateAlertRuleTemplateRequest) SetLang(v string) *UpdateAlertRuleTemplateRequest {
	s.Lang = &v
	return s
}

func (s *UpdateAlertRuleTemplateRequest) SetTemplateBody(v *AlertRuleTemplateBody) *UpdateAlertRuleTemplateRequest {
	s.TemplateBody = v
	return s
}

func (s *UpdateAlertRuleTemplateRequest) SetUuid(v string) *UpdateAlertRuleTemplateRequest {
	s.Uuid = &v
	return s
}

func (s *UpdateAlertRuleTemplateRequest) Validate() error {
	if s.TemplateBody != nil {
		if err := s.TemplateBody.Validate(); err != nil {
			return err
		}
	}
	return nil
}

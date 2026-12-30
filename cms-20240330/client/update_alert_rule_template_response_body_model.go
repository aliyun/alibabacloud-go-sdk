// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertRuleTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *AlertRuleTemplate) *UpdateAlertRuleTemplateResponseBody
	GetData() *AlertRuleTemplate
	SetRequestId(v string) *UpdateAlertRuleTemplateResponseBody
	GetRequestId() *string
}

type UpdateAlertRuleTemplateResponseBody struct {
	// The updated alert rule template.
	Data *AlertRuleTemplate `json:"data,omitempty" xml:"data,omitempty"`
	// Id of the request
	//
	// example:
	//
	// a553bbf8-4899-4532-820a-b2836567659d
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateAlertRuleTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertRuleTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAlertRuleTemplateResponseBody) GetData() *AlertRuleTemplate {
	return s.Data
}

func (s *UpdateAlertRuleTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAlertRuleTemplateResponseBody) SetData(v *AlertRuleTemplate) *UpdateAlertRuleTemplateResponseBody {
	s.Data = v
	return s
}

func (s *UpdateAlertRuleTemplateResponseBody) SetRequestId(v string) *UpdateAlertRuleTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAlertRuleTemplateResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

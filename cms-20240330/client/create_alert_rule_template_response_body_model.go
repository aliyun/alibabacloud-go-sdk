// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAlertRuleTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *AlertRuleTemplate) *CreateAlertRuleTemplateResponseBody
	GetData() *AlertRuleTemplate
	SetRequestId(v string) *CreateAlertRuleTemplateResponseBody
	GetRequestId() *string
}

type CreateAlertRuleTemplateResponseBody struct {
	// The alert rule template information returned upon successful creation.
	Data *AlertRuleTemplate `json:"data,omitempty" xml:"data,omitempty"`
	// Id of the request
	//
	// example:
	//
	// A73C8D61-5B24-4FA1-9C62-0B3D5478E21F
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateAlertRuleTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAlertRuleTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAlertRuleTemplateResponseBody) GetData() *AlertRuleTemplate {
	return s.Data
}

func (s *CreateAlertRuleTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAlertRuleTemplateResponseBody) SetData(v *AlertRuleTemplate) *CreateAlertRuleTemplateResponseBody {
	s.Data = v
	return s
}

func (s *CreateAlertRuleTemplateResponseBody) SetRequestId(v string) *CreateAlertRuleTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAlertRuleTemplateResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

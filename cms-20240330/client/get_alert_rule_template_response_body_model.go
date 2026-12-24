// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAlertRuleTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *AlertRuleTemplate) *GetAlertRuleTemplateResponseBody
	GetData() *AlertRuleTemplate
	SetRequestId(v string) *GetAlertRuleTemplateResponseBody
	GetRequestId() *string
}

type GetAlertRuleTemplateResponseBody struct {
	// The details of the queried alert rule template.
	Data *AlertRuleTemplate `json:"data,omitempty" xml:"data,omitempty"`
	// Id of the request
	//
	// example:
	//
	// A83F1C42-6B5E-4D19-9F02-78C0A1B3D5E7
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetAlertRuleTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAlertRuleTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *GetAlertRuleTemplateResponseBody) GetData() *AlertRuleTemplate {
	return s.Data
}

func (s *GetAlertRuleTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAlertRuleTemplateResponseBody) SetData(v *AlertRuleTemplate) *GetAlertRuleTemplateResponseBody {
	s.Data = v
	return s
}

func (s *GetAlertRuleTemplateResponseBody) SetRequestId(v string) *GetAlertRuleTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAlertRuleTemplateResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

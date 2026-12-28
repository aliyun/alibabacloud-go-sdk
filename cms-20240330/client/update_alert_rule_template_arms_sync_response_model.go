// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertRuleTemplateArmsSyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAlertRuleTemplateArmsSyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAlertRuleTemplateArmsSyncResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAlertRuleTemplateArmsSyncResponseBody) *UpdateAlertRuleTemplateArmsSyncResponse
	GetBody() *UpdateAlertRuleTemplateArmsSyncResponseBody
}

type UpdateAlertRuleTemplateArmsSyncResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAlertRuleTemplateArmsSyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAlertRuleTemplateArmsSyncResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertRuleTemplateArmsSyncResponse) GoString() string {
	return s.String()
}

func (s *UpdateAlertRuleTemplateArmsSyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAlertRuleTemplateArmsSyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAlertRuleTemplateArmsSyncResponse) GetBody() *UpdateAlertRuleTemplateArmsSyncResponseBody {
	return s.Body
}

func (s *UpdateAlertRuleTemplateArmsSyncResponse) SetHeaders(v map[string]*string) *UpdateAlertRuleTemplateArmsSyncResponse {
	s.Headers = v
	return s
}

func (s *UpdateAlertRuleTemplateArmsSyncResponse) SetStatusCode(v int32) *UpdateAlertRuleTemplateArmsSyncResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAlertRuleTemplateArmsSyncResponse) SetBody(v *UpdateAlertRuleTemplateArmsSyncResponseBody) *UpdateAlertRuleTemplateArmsSyncResponse {
	s.Body = v
	return s
}

func (s *UpdateAlertRuleTemplateArmsSyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

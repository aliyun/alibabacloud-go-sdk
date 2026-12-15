// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableAlertEventIntegrationPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableAlertEventIntegrationPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableAlertEventIntegrationPolicyResponse
	GetStatusCode() *int32
	SetBody(v *DisableAlertEventIntegrationPolicyResponseBody) *DisableAlertEventIntegrationPolicyResponse
	GetBody() *DisableAlertEventIntegrationPolicyResponseBody
}

type DisableAlertEventIntegrationPolicyResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableAlertEventIntegrationPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableAlertEventIntegrationPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableAlertEventIntegrationPolicyResponse) GoString() string {
	return s.String()
}

func (s *DisableAlertEventIntegrationPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableAlertEventIntegrationPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableAlertEventIntegrationPolicyResponse) GetBody() *DisableAlertEventIntegrationPolicyResponseBody {
	return s.Body
}

func (s *DisableAlertEventIntegrationPolicyResponse) SetHeaders(v map[string]*string) *DisableAlertEventIntegrationPolicyResponse {
	s.Headers = v
	return s
}

func (s *DisableAlertEventIntegrationPolicyResponse) SetStatusCode(v int32) *DisableAlertEventIntegrationPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableAlertEventIntegrationPolicyResponse) SetBody(v *DisableAlertEventIntegrationPolicyResponseBody) *DisableAlertEventIntegrationPolicyResponse {
	s.Body = v
	return s
}

func (s *DisableAlertEventIntegrationPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

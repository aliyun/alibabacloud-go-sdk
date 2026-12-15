// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertEventIntegrationPolicyTokenResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAlertEventIntegrationPolicyTokenResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAlertEventIntegrationPolicyTokenResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAlertEventIntegrationPolicyTokenResponseBody) *UpdateAlertEventIntegrationPolicyTokenResponse
	GetBody() *UpdateAlertEventIntegrationPolicyTokenResponseBody
}

type UpdateAlertEventIntegrationPolicyTokenResponse struct {
	Headers    map[string]*string                                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAlertEventIntegrationPolicyTokenResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAlertEventIntegrationPolicyTokenResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertEventIntegrationPolicyTokenResponse) GoString() string {
	return s.String()
}

func (s *UpdateAlertEventIntegrationPolicyTokenResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAlertEventIntegrationPolicyTokenResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAlertEventIntegrationPolicyTokenResponse) GetBody() *UpdateAlertEventIntegrationPolicyTokenResponseBody {
	return s.Body
}

func (s *UpdateAlertEventIntegrationPolicyTokenResponse) SetHeaders(v map[string]*string) *UpdateAlertEventIntegrationPolicyTokenResponse {
	s.Headers = v
	return s
}

func (s *UpdateAlertEventIntegrationPolicyTokenResponse) SetStatusCode(v int32) *UpdateAlertEventIntegrationPolicyTokenResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAlertEventIntegrationPolicyTokenResponse) SetBody(v *UpdateAlertEventIntegrationPolicyTokenResponseBody) *UpdateAlertEventIntegrationPolicyTokenResponse {
	s.Body = v
	return s
}

func (s *UpdateAlertEventIntegrationPolicyTokenResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

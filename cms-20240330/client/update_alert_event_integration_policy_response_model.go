// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertEventIntegrationPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAlertEventIntegrationPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAlertEventIntegrationPolicyResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAlertEventIntegrationPolicyResponseBody) *UpdateAlertEventIntegrationPolicyResponse
	GetBody() *UpdateAlertEventIntegrationPolicyResponseBody
}

type UpdateAlertEventIntegrationPolicyResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAlertEventIntegrationPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAlertEventIntegrationPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertEventIntegrationPolicyResponse) GoString() string {
	return s.String()
}

func (s *UpdateAlertEventIntegrationPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAlertEventIntegrationPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAlertEventIntegrationPolicyResponse) GetBody() *UpdateAlertEventIntegrationPolicyResponseBody {
	return s.Body
}

func (s *UpdateAlertEventIntegrationPolicyResponse) SetHeaders(v map[string]*string) *UpdateAlertEventIntegrationPolicyResponse {
	s.Headers = v
	return s
}

func (s *UpdateAlertEventIntegrationPolicyResponse) SetStatusCode(v int32) *UpdateAlertEventIntegrationPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAlertEventIntegrationPolicyResponse) SetBody(v *UpdateAlertEventIntegrationPolicyResponseBody) *UpdateAlertEventIntegrationPolicyResponse {
	s.Body = v
	return s
}

func (s *UpdateAlertEventIntegrationPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAlertEventIntegrationPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateAlertEventIntegrationPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateAlertEventIntegrationPolicyResponse
	GetStatusCode() *int32
	SetBody(v *CreateAlertEventIntegrationPolicyResponseBody) *CreateAlertEventIntegrationPolicyResponse
	GetBody() *CreateAlertEventIntegrationPolicyResponseBody
}

type CreateAlertEventIntegrationPolicyResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAlertEventIntegrationPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAlertEventIntegrationPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateAlertEventIntegrationPolicyResponse) GoString() string {
	return s.String()
}

func (s *CreateAlertEventIntegrationPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAlertEventIntegrationPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateAlertEventIntegrationPolicyResponse) GetBody() *CreateAlertEventIntegrationPolicyResponseBody {
	return s.Body
}

func (s *CreateAlertEventIntegrationPolicyResponse) SetHeaders(v map[string]*string) *CreateAlertEventIntegrationPolicyResponse {
	s.Headers = v
	return s
}

func (s *CreateAlertEventIntegrationPolicyResponse) SetStatusCode(v int32) *CreateAlertEventIntegrationPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAlertEventIntegrationPolicyResponse) SetBody(v *CreateAlertEventIntegrationPolicyResponseBody) *CreateAlertEventIntegrationPolicyResponse {
	s.Body = v
	return s
}

func (s *CreateAlertEventIntegrationPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

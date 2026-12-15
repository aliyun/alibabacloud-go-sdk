// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAlertEventIntegrationPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAlertEventIntegrationPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAlertEventIntegrationPolicyResponse
	GetStatusCode() *int32
	SetBody(v *GetAlertEventIntegrationPolicyResponseBody) *GetAlertEventIntegrationPolicyResponse
	GetBody() *GetAlertEventIntegrationPolicyResponseBody
}

type GetAlertEventIntegrationPolicyResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAlertEventIntegrationPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAlertEventIntegrationPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAlertEventIntegrationPolicyResponse) GoString() string {
	return s.String()
}

func (s *GetAlertEventIntegrationPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAlertEventIntegrationPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAlertEventIntegrationPolicyResponse) GetBody() *GetAlertEventIntegrationPolicyResponseBody {
	return s.Body
}

func (s *GetAlertEventIntegrationPolicyResponse) SetHeaders(v map[string]*string) *GetAlertEventIntegrationPolicyResponse {
	s.Headers = v
	return s
}

func (s *GetAlertEventIntegrationPolicyResponse) SetStatusCode(v int32) *GetAlertEventIntegrationPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAlertEventIntegrationPolicyResponse) SetBody(v *GetAlertEventIntegrationPolicyResponseBody) *GetAlertEventIntegrationPolicyResponse {
	s.Body = v
	return s
}

func (s *GetAlertEventIntegrationPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

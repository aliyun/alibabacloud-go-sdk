// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAlertEventIntegrationPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteAlertEventIntegrationPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteAlertEventIntegrationPolicyResponse
	GetStatusCode() *int32
	SetBody(v *DeleteAlertEventIntegrationPolicyResponseBody) *DeleteAlertEventIntegrationPolicyResponse
	GetBody() *DeleteAlertEventIntegrationPolicyResponseBody
}

type DeleteAlertEventIntegrationPolicyResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteAlertEventIntegrationPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteAlertEventIntegrationPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteAlertEventIntegrationPolicyResponse) GoString() string {
	return s.String()
}

func (s *DeleteAlertEventIntegrationPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteAlertEventIntegrationPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteAlertEventIntegrationPolicyResponse) GetBody() *DeleteAlertEventIntegrationPolicyResponseBody {
	return s.Body
}

func (s *DeleteAlertEventIntegrationPolicyResponse) SetHeaders(v map[string]*string) *DeleteAlertEventIntegrationPolicyResponse {
	s.Headers = v
	return s
}

func (s *DeleteAlertEventIntegrationPolicyResponse) SetStatusCode(v int32) *DeleteAlertEventIntegrationPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteAlertEventIntegrationPolicyResponse) SetBody(v *DeleteAlertEventIntegrationPolicyResponseBody) *DeleteAlertEventIntegrationPolicyResponse {
	s.Body = v
	return s
}

func (s *DeleteAlertEventIntegrationPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

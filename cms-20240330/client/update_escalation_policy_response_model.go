// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEscalationPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateEscalationPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateEscalationPolicyResponse
	GetStatusCode() *int32
	SetBody(v *UpdateEscalationPolicyResponseBody) *UpdateEscalationPolicyResponse
	GetBody() *UpdateEscalationPolicyResponseBody
}

type UpdateEscalationPolicyResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateEscalationPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateEscalationPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateEscalationPolicyResponse) GoString() string {
	return s.String()
}

func (s *UpdateEscalationPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateEscalationPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateEscalationPolicyResponse) GetBody() *UpdateEscalationPolicyResponseBody {
	return s.Body
}

func (s *UpdateEscalationPolicyResponse) SetHeaders(v map[string]*string) *UpdateEscalationPolicyResponse {
	s.Headers = v
	return s
}

func (s *UpdateEscalationPolicyResponse) SetStatusCode(v int32) *UpdateEscalationPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateEscalationPolicyResponse) SetBody(v *UpdateEscalationPolicyResponseBody) *UpdateEscalationPolicyResponse {
	s.Body = v
	return s
}

func (s *UpdateEscalationPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

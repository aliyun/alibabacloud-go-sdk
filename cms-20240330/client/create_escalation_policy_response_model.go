// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateEscalationPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateEscalationPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateEscalationPolicyResponse
	GetStatusCode() *int32
	SetBody(v *CreateEscalationPolicyResponseBody) *CreateEscalationPolicyResponse
	GetBody() *CreateEscalationPolicyResponseBody
}

type CreateEscalationPolicyResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateEscalationPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateEscalationPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateEscalationPolicyResponse) GoString() string {
	return s.String()
}

func (s *CreateEscalationPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateEscalationPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateEscalationPolicyResponse) GetBody() *CreateEscalationPolicyResponseBody {
	return s.Body
}

func (s *CreateEscalationPolicyResponse) SetHeaders(v map[string]*string) *CreateEscalationPolicyResponse {
	s.Headers = v
	return s
}

func (s *CreateEscalationPolicyResponse) SetStatusCode(v int32) *CreateEscalationPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateEscalationPolicyResponse) SetBody(v *CreateEscalationPolicyResponseBody) *CreateEscalationPolicyResponse {
	s.Body = v
	return s
}

func (s *CreateEscalationPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

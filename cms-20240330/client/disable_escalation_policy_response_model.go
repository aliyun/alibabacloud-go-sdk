// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableEscalationPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableEscalationPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableEscalationPolicyResponse
	GetStatusCode() *int32
	SetBody(v *DisableEscalationPolicyResponseBody) *DisableEscalationPolicyResponse
	GetBody() *DisableEscalationPolicyResponseBody
}

type DisableEscalationPolicyResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableEscalationPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableEscalationPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableEscalationPolicyResponse) GoString() string {
	return s.String()
}

func (s *DisableEscalationPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableEscalationPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableEscalationPolicyResponse) GetBody() *DisableEscalationPolicyResponseBody {
	return s.Body
}

func (s *DisableEscalationPolicyResponse) SetHeaders(v map[string]*string) *DisableEscalationPolicyResponse {
	s.Headers = v
	return s
}

func (s *DisableEscalationPolicyResponse) SetStatusCode(v int32) *DisableEscalationPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableEscalationPolicyResponse) SetBody(v *DisableEscalationPolicyResponseBody) *DisableEscalationPolicyResponse {
	s.Body = v
	return s
}

func (s *DisableEscalationPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

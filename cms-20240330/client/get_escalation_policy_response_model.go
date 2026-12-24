// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEscalationPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetEscalationPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetEscalationPolicyResponse
	GetStatusCode() *int32
	SetBody(v *GetEscalationPolicyResponseBody) *GetEscalationPolicyResponse
	GetBody() *GetEscalationPolicyResponseBody
}

type GetEscalationPolicyResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetEscalationPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetEscalationPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s GetEscalationPolicyResponse) GoString() string {
	return s.String()
}

func (s *GetEscalationPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetEscalationPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetEscalationPolicyResponse) GetBody() *GetEscalationPolicyResponseBody {
	return s.Body
}

func (s *GetEscalationPolicyResponse) SetHeaders(v map[string]*string) *GetEscalationPolicyResponse {
	s.Headers = v
	return s
}

func (s *GetEscalationPolicyResponse) SetStatusCode(v int32) *GetEscalationPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *GetEscalationPolicyResponse) SetBody(v *GetEscalationPolicyResponseBody) *GetEscalationPolicyResponse {
	s.Body = v
	return s
}

func (s *GetEscalationPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

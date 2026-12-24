// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteEscalationPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteEscalationPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteEscalationPolicyResponse
	GetStatusCode() *int32
	SetBody(v *DeleteEscalationPolicyResponseBody) *DeleteEscalationPolicyResponse
	GetBody() *DeleteEscalationPolicyResponseBody
}

type DeleteEscalationPolicyResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteEscalationPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteEscalationPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteEscalationPolicyResponse) GoString() string {
	return s.String()
}

func (s *DeleteEscalationPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteEscalationPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteEscalationPolicyResponse) GetBody() *DeleteEscalationPolicyResponseBody {
	return s.Body
}

func (s *DeleteEscalationPolicyResponse) SetHeaders(v map[string]*string) *DeleteEscalationPolicyResponse {
	s.Headers = v
	return s
}

func (s *DeleteEscalationPolicyResponse) SetStatusCode(v int32) *DeleteEscalationPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteEscalationPolicyResponse) SetBody(v *DeleteEscalationPolicyResponseBody) *DeleteEscalationPolicyResponse {
	s.Body = v
	return s
}

func (s *DeleteEscalationPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

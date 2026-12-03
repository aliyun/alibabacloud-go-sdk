// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTerminalPolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteTerminalPolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteTerminalPolicyResponse
	GetStatusCode() *int32
	SetBody(v *DeleteTerminalPolicyResponseBody) *DeleteTerminalPolicyResponse
	GetBody() *DeleteTerminalPolicyResponseBody
}

type DeleteTerminalPolicyResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteTerminalPolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteTerminalPolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteTerminalPolicyResponse) GoString() string {
	return s.String()
}

func (s *DeleteTerminalPolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteTerminalPolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteTerminalPolicyResponse) GetBody() *DeleteTerminalPolicyResponseBody {
	return s.Body
}

func (s *DeleteTerminalPolicyResponse) SetHeaders(v map[string]*string) *DeleteTerminalPolicyResponse {
	s.Headers = v
	return s
}

func (s *DeleteTerminalPolicyResponse) SetStatusCode(v int32) *DeleteTerminalPolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteTerminalPolicyResponse) SetBody(v *DeleteTerminalPolicyResponseBody) *DeleteTerminalPolicyResponse {
	s.Body = v
	return s
}

func (s *DeleteTerminalPolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

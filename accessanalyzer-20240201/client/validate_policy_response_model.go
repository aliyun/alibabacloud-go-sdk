// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iValidatePolicyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ValidatePolicyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ValidatePolicyResponse
	GetStatusCode() *int32
	SetBody(v *ValidatePolicyResponseBody) *ValidatePolicyResponse
	GetBody() *ValidatePolicyResponseBody
}

type ValidatePolicyResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ValidatePolicyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ValidatePolicyResponse) String() string {
	return dara.Prettify(s)
}

func (s ValidatePolicyResponse) GoString() string {
	return s.String()
}

func (s *ValidatePolicyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ValidatePolicyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ValidatePolicyResponse) GetBody() *ValidatePolicyResponseBody {
	return s.Body
}

func (s *ValidatePolicyResponse) SetHeaders(v map[string]*string) *ValidatePolicyResponse {
	s.Headers = v
	return s
}

func (s *ValidatePolicyResponse) SetStatusCode(v int32) *ValidatePolicyResponse {
	s.StatusCode = &v
	return s
}

func (s *ValidatePolicyResponse) SetBody(v *ValidatePolicyResponseBody) *ValidatePolicyResponse {
	s.Body = v
	return s
}

func (s *ValidatePolicyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

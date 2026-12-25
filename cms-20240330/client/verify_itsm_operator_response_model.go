// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVerifyItsmOperatorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *VerifyItsmOperatorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *VerifyItsmOperatorResponse
	GetStatusCode() *int32
	SetBody(v *VerifyItsmOperatorResponseBody) *VerifyItsmOperatorResponse
	GetBody() *VerifyItsmOperatorResponseBody
}

type VerifyItsmOperatorResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *VerifyItsmOperatorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s VerifyItsmOperatorResponse) String() string {
	return dara.Prettify(s)
}

func (s VerifyItsmOperatorResponse) GoString() string {
	return s.String()
}

func (s *VerifyItsmOperatorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *VerifyItsmOperatorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *VerifyItsmOperatorResponse) GetBody() *VerifyItsmOperatorResponseBody {
	return s.Body
}

func (s *VerifyItsmOperatorResponse) SetHeaders(v map[string]*string) *VerifyItsmOperatorResponse {
	s.Headers = v
	return s
}

func (s *VerifyItsmOperatorResponse) SetStatusCode(v int32) *VerifyItsmOperatorResponse {
	s.StatusCode = &v
	return s
}

func (s *VerifyItsmOperatorResponse) SetBody(v *VerifyItsmOperatorResponseBody) *VerifyItsmOperatorResponse {
	s.Body = v
	return s
}

func (s *VerifyItsmOperatorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

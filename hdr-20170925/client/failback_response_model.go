// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFailbackResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *FailbackResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *FailbackResponse
	GetStatusCode() *int32
	SetBody(v *FailbackResponseBody) *FailbackResponse
	GetBody() *FailbackResponseBody
}

type FailbackResponse struct {
	Headers    map[string]*string    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *FailbackResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s FailbackResponse) String() string {
	return dara.Prettify(s)
}

func (s FailbackResponse) GoString() string {
	return s.String()
}

func (s *FailbackResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *FailbackResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *FailbackResponse) GetBody() *FailbackResponseBody {
	return s.Body
}

func (s *FailbackResponse) SetHeaders(v map[string]*string) *FailbackResponse {
	s.Headers = v
	return s
}

func (s *FailbackResponse) SetStatusCode(v int32) *FailbackResponse {
	s.StatusCode = &v
	return s
}

func (s *FailbackResponse) SetBody(v *FailbackResponseBody) *FailbackResponse {
	s.Body = v
	return s
}

func (s *FailbackResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

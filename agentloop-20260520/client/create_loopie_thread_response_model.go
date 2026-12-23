// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLoopieThreadResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateLoopieThreadResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateLoopieThreadResponse
	GetStatusCode() *int32
	SetBody(v *CreateLoopieThreadResponseBody) *CreateLoopieThreadResponse
	GetBody() *CreateLoopieThreadResponseBody
}

type CreateLoopieThreadResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateLoopieThreadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateLoopieThreadResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateLoopieThreadResponse) GoString() string {
	return s.String()
}

func (s *CreateLoopieThreadResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateLoopieThreadResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateLoopieThreadResponse) GetBody() *CreateLoopieThreadResponseBody {
	return s.Body
}

func (s *CreateLoopieThreadResponse) SetHeaders(v map[string]*string) *CreateLoopieThreadResponse {
	s.Headers = v
	return s
}

func (s *CreateLoopieThreadResponse) SetStatusCode(v int32) *CreateLoopieThreadResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateLoopieThreadResponse) SetBody(v *CreateLoopieThreadResponseBody) *CreateLoopieThreadResponse {
	s.Body = v
	return s
}

func (s *CreateLoopieThreadResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

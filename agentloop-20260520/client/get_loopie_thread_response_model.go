// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLoopieThreadResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetLoopieThreadResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetLoopieThreadResponse
	GetStatusCode() *int32
	SetBody(v *GetLoopieThreadResponseBody) *GetLoopieThreadResponse
	GetBody() *GetLoopieThreadResponseBody
}

type GetLoopieThreadResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetLoopieThreadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetLoopieThreadResponse) String() string {
	return dara.Prettify(s)
}

func (s GetLoopieThreadResponse) GoString() string {
	return s.String()
}

func (s *GetLoopieThreadResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetLoopieThreadResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetLoopieThreadResponse) GetBody() *GetLoopieThreadResponseBody {
	return s.Body
}

func (s *GetLoopieThreadResponse) SetHeaders(v map[string]*string) *GetLoopieThreadResponse {
	s.Headers = v
	return s
}

func (s *GetLoopieThreadResponse) SetStatusCode(v int32) *GetLoopieThreadResponse {
	s.StatusCode = &v
	return s
}

func (s *GetLoopieThreadResponse) SetBody(v *GetLoopieThreadResponseBody) *GetLoopieThreadResponse {
	s.Body = v
	return s
}

func (s *GetLoopieThreadResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendRcsMessageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SendRcsMessageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SendRcsMessageResponse
	GetStatusCode() *int32
	SetBody(v *SendRcsMessageResponseBody) *SendRcsMessageResponse
	GetBody() *SendRcsMessageResponseBody
}

type SendRcsMessageResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SendRcsMessageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SendRcsMessageResponse) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageResponse) GoString() string {
	return s.String()
}

func (s *SendRcsMessageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SendRcsMessageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SendRcsMessageResponse) GetBody() *SendRcsMessageResponseBody {
	return s.Body
}

func (s *SendRcsMessageResponse) SetHeaders(v map[string]*string) *SendRcsMessageResponse {
	s.Headers = v
	return s
}

func (s *SendRcsMessageResponse) SetStatusCode(v int32) *SendRcsMessageResponse {
	s.StatusCode = &v
	return s
}

func (s *SendRcsMessageResponse) SetBody(v *SendRcsMessageResponseBody) *SendRcsMessageResponse {
	s.Body = v
	return s
}

func (s *SendRcsMessageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

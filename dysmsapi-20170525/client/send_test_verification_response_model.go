// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendTestVerificationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SendTestVerificationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SendTestVerificationResponse
	GetStatusCode() *int32
	SetBody(v *SendTestVerificationResponseBody) *SendTestVerificationResponse
	GetBody() *SendTestVerificationResponseBody
}

type SendTestVerificationResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SendTestVerificationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SendTestVerificationResponse) String() string {
	return dara.Prettify(s)
}

func (s SendTestVerificationResponse) GoString() string {
	return s.String()
}

func (s *SendTestVerificationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SendTestVerificationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SendTestVerificationResponse) GetBody() *SendTestVerificationResponseBody {
	return s.Body
}

func (s *SendTestVerificationResponse) SetHeaders(v map[string]*string) *SendTestVerificationResponse {
	s.Headers = v
	return s
}

func (s *SendTestVerificationResponse) SetStatusCode(v int32) *SendTestVerificationResponse {
	s.StatusCode = &v
	return s
}

func (s *SendTestVerificationResponse) SetBody(v *SendTestVerificationResponseBody) *SendTestVerificationResponse {
	s.Body = v
	return s
}

func (s *SendTestVerificationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

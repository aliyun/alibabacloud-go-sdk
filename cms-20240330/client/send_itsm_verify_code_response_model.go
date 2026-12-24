// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendItsmVerifyCodeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SendItsmVerifyCodeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SendItsmVerifyCodeResponse
	GetStatusCode() *int32
	SetBody(v *SendItsmVerifyCodeResponseBody) *SendItsmVerifyCodeResponse
	GetBody() *SendItsmVerifyCodeResponseBody
}

type SendItsmVerifyCodeResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SendItsmVerifyCodeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SendItsmVerifyCodeResponse) String() string {
	return dara.Prettify(s)
}

func (s SendItsmVerifyCodeResponse) GoString() string {
	return s.String()
}

func (s *SendItsmVerifyCodeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SendItsmVerifyCodeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SendItsmVerifyCodeResponse) GetBody() *SendItsmVerifyCodeResponseBody {
	return s.Body
}

func (s *SendItsmVerifyCodeResponse) SetHeaders(v map[string]*string) *SendItsmVerifyCodeResponse {
	s.Headers = v
	return s
}

func (s *SendItsmVerifyCodeResponse) SetStatusCode(v int32) *SendItsmVerifyCodeResponse {
	s.StatusCode = &v
	return s
}

func (s *SendItsmVerifyCodeResponse) SetBody(v *SendItsmVerifyCodeResponseBody) *SendItsmVerifyCodeResponse {
	s.Body = v
	return s
}

func (s *SendItsmVerifyCodeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

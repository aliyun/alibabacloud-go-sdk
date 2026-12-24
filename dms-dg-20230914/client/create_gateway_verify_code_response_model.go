// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayVerifyCodeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateGatewayVerifyCodeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateGatewayVerifyCodeResponse
	GetStatusCode() *int32
	SetBody(v *CreateGatewayVerifyCodeResponseBody) *CreateGatewayVerifyCodeResponse
	GetBody() *CreateGatewayVerifyCodeResponseBody
}

type CreateGatewayVerifyCodeResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateGatewayVerifyCodeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateGatewayVerifyCodeResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayVerifyCodeResponse) GoString() string {
	return s.String()
}

func (s *CreateGatewayVerifyCodeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateGatewayVerifyCodeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateGatewayVerifyCodeResponse) GetBody() *CreateGatewayVerifyCodeResponseBody {
	return s.Body
}

func (s *CreateGatewayVerifyCodeResponse) SetHeaders(v map[string]*string) *CreateGatewayVerifyCodeResponse {
	s.Headers = v
	return s
}

func (s *CreateGatewayVerifyCodeResponse) SetStatusCode(v int32) *CreateGatewayVerifyCodeResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateGatewayVerifyCodeResponse) SetBody(v *CreateGatewayVerifyCodeResponseBody) *CreateGatewayVerifyCodeResponse {
	s.Body = v
	return s
}

func (s *CreateGatewayVerifyCodeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

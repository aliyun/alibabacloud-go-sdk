// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperateThirdAppSecretsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OperateThirdAppSecretsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OperateThirdAppSecretsResponse
	GetStatusCode() *int32
	SetBody(v *OperateThirdAppSecretsResponseBody) *OperateThirdAppSecretsResponse
	GetBody() *OperateThirdAppSecretsResponseBody
}

type OperateThirdAppSecretsResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OperateThirdAppSecretsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OperateThirdAppSecretsResponse) String() string {
	return dara.Prettify(s)
}

func (s OperateThirdAppSecretsResponse) GoString() string {
	return s.String()
}

func (s *OperateThirdAppSecretsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OperateThirdAppSecretsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OperateThirdAppSecretsResponse) GetBody() *OperateThirdAppSecretsResponseBody {
	return s.Body
}

func (s *OperateThirdAppSecretsResponse) SetHeaders(v map[string]*string) *OperateThirdAppSecretsResponse {
	s.Headers = v
	return s
}

func (s *OperateThirdAppSecretsResponse) SetStatusCode(v int32) *OperateThirdAppSecretsResponse {
	s.StatusCode = &v
	return s
}

func (s *OperateThirdAppSecretsResponse) SetBody(v *OperateThirdAppSecretsResponseBody) *OperateThirdAppSecretsResponse {
	s.Body = v
	return s
}

func (s *OperateThirdAppSecretsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

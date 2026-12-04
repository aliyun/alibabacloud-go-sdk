// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLivyProxyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *LivyProxyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *LivyProxyResponse
	GetStatusCode() *int32
	SetBody(v *LivyProxyResponseBody) *LivyProxyResponse
	GetBody() *LivyProxyResponseBody
}

type LivyProxyResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *LivyProxyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s LivyProxyResponse) String() string {
	return dara.Prettify(s)
}

func (s LivyProxyResponse) GoString() string {
	return s.String()
}

func (s *LivyProxyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *LivyProxyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *LivyProxyResponse) GetBody() *LivyProxyResponseBody {
	return s.Body
}

func (s *LivyProxyResponse) SetHeaders(v map[string]*string) *LivyProxyResponse {
	s.Headers = v
	return s
}

func (s *LivyProxyResponse) SetStatusCode(v int32) *LivyProxyResponse {
	s.StatusCode = &v
	return s
}

func (s *LivyProxyResponse) SetBody(v *LivyProxyResponseBody) *LivyProxyResponse {
	s.Body = v
	return s
}

func (s *LivyProxyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

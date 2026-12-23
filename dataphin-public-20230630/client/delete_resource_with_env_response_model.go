// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteResourceWithEnvResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteResourceWithEnvResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteResourceWithEnvResponse
	GetStatusCode() *int32
	SetBody(v *DeleteResourceWithEnvResponseBody) *DeleteResourceWithEnvResponse
	GetBody() *DeleteResourceWithEnvResponseBody
}

type DeleteResourceWithEnvResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteResourceWithEnvResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteResourceWithEnvResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteResourceWithEnvResponse) GoString() string {
	return s.String()
}

func (s *DeleteResourceWithEnvResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteResourceWithEnvResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteResourceWithEnvResponse) GetBody() *DeleteResourceWithEnvResponseBody {
	return s.Body
}

func (s *DeleteResourceWithEnvResponse) SetHeaders(v map[string]*string) *DeleteResourceWithEnvResponse {
	s.Headers = v
	return s
}

func (s *DeleteResourceWithEnvResponse) SetStatusCode(v int32) *DeleteResourceWithEnvResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteResourceWithEnvResponse) SetBody(v *DeleteResourceWithEnvResponseBody) *DeleteResourceWithEnvResponse {
	s.Body = v
	return s
}

func (s *DeleteResourceWithEnvResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

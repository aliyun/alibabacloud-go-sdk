// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetLoginConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetLoginConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetLoginConfigResponse
	GetStatusCode() *int32
	SetBody(v *SetLoginConfigResponseBody) *SetLoginConfigResponse
	GetBody() *SetLoginConfigResponseBody
}

type SetLoginConfigResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetLoginConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetLoginConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s SetLoginConfigResponse) GoString() string {
	return s.String()
}

func (s *SetLoginConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetLoginConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetLoginConfigResponse) GetBody() *SetLoginConfigResponseBody {
	return s.Body
}

func (s *SetLoginConfigResponse) SetHeaders(v map[string]*string) *SetLoginConfigResponse {
	s.Headers = v
	return s
}

func (s *SetLoginConfigResponse) SetStatusCode(v int32) *SetLoginConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *SetLoginConfigResponse) SetBody(v *SetLoginConfigResponseBody) *SetLoginConfigResponse {
	s.Body = v
	return s
}

func (s *SetLoginConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

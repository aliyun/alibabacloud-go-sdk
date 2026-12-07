// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomProxyServerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteCustomProxyServerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteCustomProxyServerResponse
	GetStatusCode() *int32
	SetBody(v *DeleteCustomProxyServerResponseBody) *DeleteCustomProxyServerResponse
	GetBody() *DeleteCustomProxyServerResponseBody
}

type DeleteCustomProxyServerResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteCustomProxyServerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteCustomProxyServerResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomProxyServerResponse) GoString() string {
	return s.String()
}

func (s *DeleteCustomProxyServerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteCustomProxyServerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteCustomProxyServerResponse) GetBody() *DeleteCustomProxyServerResponseBody {
	return s.Body
}

func (s *DeleteCustomProxyServerResponse) SetHeaders(v map[string]*string) *DeleteCustomProxyServerResponse {
	s.Headers = v
	return s
}

func (s *DeleteCustomProxyServerResponse) SetStatusCode(v int32) *DeleteCustomProxyServerResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteCustomProxyServerResponse) SetBody(v *DeleteCustomProxyServerResponseBody) *DeleteCustomProxyServerResponse {
	s.Body = v
	return s
}

func (s *DeleteCustomProxyServerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVpcConnectionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListVpcConnectionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListVpcConnectionsResponse
	GetStatusCode() *int32
	SetBody(v *ListVpcConnectionsResponseBody) *ListVpcConnectionsResponse
	GetBody() *ListVpcConnectionsResponseBody
}

type ListVpcConnectionsResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListVpcConnectionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListVpcConnectionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListVpcConnectionsResponse) GoString() string {
	return s.String()
}

func (s *ListVpcConnectionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListVpcConnectionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListVpcConnectionsResponse) GetBody() *ListVpcConnectionsResponseBody {
	return s.Body
}

func (s *ListVpcConnectionsResponse) SetHeaders(v map[string]*string) *ListVpcConnectionsResponse {
	s.Headers = v
	return s
}

func (s *ListVpcConnectionsResponse) SetStatusCode(v int32) *ListVpcConnectionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListVpcConnectionsResponse) SetBody(v *ListVpcConnectionsResponseBody) *ListVpcConnectionsResponse {
	s.Body = v
	return s
}

func (s *ListVpcConnectionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

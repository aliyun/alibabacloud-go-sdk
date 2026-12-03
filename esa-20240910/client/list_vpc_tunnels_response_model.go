// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVpcTunnelsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListVpcTunnelsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListVpcTunnelsResponse
	GetStatusCode() *int32
	SetBody(v *ListVpcTunnelsResponseBody) *ListVpcTunnelsResponse
	GetBody() *ListVpcTunnelsResponseBody
}

type ListVpcTunnelsResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListVpcTunnelsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListVpcTunnelsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListVpcTunnelsResponse) GoString() string {
	return s.String()
}

func (s *ListVpcTunnelsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListVpcTunnelsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListVpcTunnelsResponse) GetBody() *ListVpcTunnelsResponseBody {
	return s.Body
}

func (s *ListVpcTunnelsResponse) SetHeaders(v map[string]*string) *ListVpcTunnelsResponse {
	s.Headers = v
	return s
}

func (s *ListVpcTunnelsResponse) SetStatusCode(v int32) *ListVpcTunnelsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListVpcTunnelsResponse) SetBody(v *ListVpcTunnelsResponseBody) *ListVpcTunnelsResponse {
	s.Body = v
	return s
}

func (s *ListVpcTunnelsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

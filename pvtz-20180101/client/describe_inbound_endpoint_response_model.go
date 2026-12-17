// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInboundEndpointResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeInboundEndpointResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeInboundEndpointResponse
	GetStatusCode() *int32
	SetBody(v *DescribeInboundEndpointResponseBody) *DescribeInboundEndpointResponse
	GetBody() *DescribeInboundEndpointResponseBody
}

type DescribeInboundEndpointResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeInboundEndpointResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeInboundEndpointResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeInboundEndpointResponse) GoString() string {
	return s.String()
}

func (s *DescribeInboundEndpointResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeInboundEndpointResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeInboundEndpointResponse) GetBody() *DescribeInboundEndpointResponseBody {
	return s.Body
}

func (s *DescribeInboundEndpointResponse) SetHeaders(v map[string]*string) *DescribeInboundEndpointResponse {
	s.Headers = v
	return s
}

func (s *DescribeInboundEndpointResponse) SetStatusCode(v int32) *DescribeInboundEndpointResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeInboundEndpointResponse) SetBody(v *DescribeInboundEndpointResponseBody) *DescribeInboundEndpointResponse {
	s.Body = v
	return s
}

func (s *DescribeInboundEndpointResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

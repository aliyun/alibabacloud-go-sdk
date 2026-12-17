// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInboundEndpointsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeInboundEndpointsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeInboundEndpointsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeInboundEndpointsResponseBody) *DescribeInboundEndpointsResponse
	GetBody() *DescribeInboundEndpointsResponseBody
}

type DescribeInboundEndpointsResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeInboundEndpointsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeInboundEndpointsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeInboundEndpointsResponse) GoString() string {
	return s.String()
}

func (s *DescribeInboundEndpointsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeInboundEndpointsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeInboundEndpointsResponse) GetBody() *DescribeInboundEndpointsResponseBody {
	return s.Body
}

func (s *DescribeInboundEndpointsResponse) SetHeaders(v map[string]*string) *DescribeInboundEndpointsResponse {
	s.Headers = v
	return s
}

func (s *DescribeInboundEndpointsResponse) SetStatusCode(v int32) *DescribeInboundEndpointsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeInboundEndpointsResponse) SetBody(v *DescribeInboundEndpointsResponseBody) *DescribeInboundEndpointsResponse {
	s.Body = v
	return s
}

func (s *DescribeInboundEndpointsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

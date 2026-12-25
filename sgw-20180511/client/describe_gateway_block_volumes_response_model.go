// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayBlockVolumesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewayBlockVolumesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewayBlockVolumesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewayBlockVolumesResponseBody) *DescribeGatewayBlockVolumesResponse
	GetBody() *DescribeGatewayBlockVolumesResponseBody
}

type DescribeGatewayBlockVolumesResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewayBlockVolumesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewayBlockVolumesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayBlockVolumesResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewayBlockVolumesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewayBlockVolumesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewayBlockVolumesResponse) GetBody() *DescribeGatewayBlockVolumesResponseBody {
	return s.Body
}

func (s *DescribeGatewayBlockVolumesResponse) SetHeaders(v map[string]*string) *DescribeGatewayBlockVolumesResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewayBlockVolumesResponse) SetStatusCode(v int32) *DescribeGatewayBlockVolumesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponse) SetBody(v *DescribeGatewayBlockVolumesResponseBody) *DescribeGatewayBlockVolumesResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewayBlockVolumesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayLocationsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewayLocationsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewayLocationsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewayLocationsResponseBody) *DescribeGatewayLocationsResponse
	GetBody() *DescribeGatewayLocationsResponseBody
}

type DescribeGatewayLocationsResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewayLocationsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewayLocationsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayLocationsResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewayLocationsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewayLocationsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewayLocationsResponse) GetBody() *DescribeGatewayLocationsResponseBody {
	return s.Body
}

func (s *DescribeGatewayLocationsResponse) SetHeaders(v map[string]*string) *DescribeGatewayLocationsResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewayLocationsResponse) SetStatusCode(v int32) *DescribeGatewayLocationsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewayLocationsResponse) SetBody(v *DescribeGatewayLocationsResponseBody) *DescribeGatewayLocationsResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewayLocationsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

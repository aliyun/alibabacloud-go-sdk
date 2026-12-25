// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayFileStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewayFileStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewayFileStatusResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewayFileStatusResponseBody) *DescribeGatewayFileStatusResponse
	GetBody() *DescribeGatewayFileStatusResponseBody
}

type DescribeGatewayFileStatusResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewayFileStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewayFileStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayFileStatusResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewayFileStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewayFileStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewayFileStatusResponse) GetBody() *DescribeGatewayFileStatusResponseBody {
	return s.Body
}

func (s *DescribeGatewayFileStatusResponse) SetHeaders(v map[string]*string) *DescribeGatewayFileStatusResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewayFileStatusResponse) SetStatusCode(v int32) *DescribeGatewayFileStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewayFileStatusResponse) SetBody(v *DescribeGatewayFileStatusResponseBody) *DescribeGatewayFileStatusResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewayFileStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayFileSharesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewayFileSharesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewayFileSharesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewayFileSharesResponseBody) *DescribeGatewayFileSharesResponse
	GetBody() *DescribeGatewayFileSharesResponseBody
}

type DescribeGatewayFileSharesResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewayFileSharesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewayFileSharesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayFileSharesResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewayFileSharesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewayFileSharesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewayFileSharesResponse) GetBody() *DescribeGatewayFileSharesResponseBody {
	return s.Body
}

func (s *DescribeGatewayFileSharesResponse) SetHeaders(v map[string]*string) *DescribeGatewayFileSharesResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewayFileSharesResponse) SetStatusCode(v int32) *DescribeGatewayFileSharesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewayFileSharesResponse) SetBody(v *DescribeGatewayFileSharesResponseBody) *DescribeGatewayFileSharesResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewayFileSharesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

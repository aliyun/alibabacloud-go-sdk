// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayTypesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewayTypesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewayTypesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewayTypesResponseBody) *DescribeGatewayTypesResponse
	GetBody() *DescribeGatewayTypesResponseBody
}

type DescribeGatewayTypesResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewayTypesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewayTypesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayTypesResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewayTypesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewayTypesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewayTypesResponse) GetBody() *DescribeGatewayTypesResponseBody {
	return s.Body
}

func (s *DescribeGatewayTypesResponse) SetHeaders(v map[string]*string) *DescribeGatewayTypesResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewayTypesResponse) SetStatusCode(v int32) *DescribeGatewayTypesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewayTypesResponse) SetBody(v *DescribeGatewayTypesResponseBody) *DescribeGatewayTypesResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewayTypesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

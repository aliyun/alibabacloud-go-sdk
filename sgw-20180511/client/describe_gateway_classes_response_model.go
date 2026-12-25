// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayClassesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewayClassesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewayClassesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewayClassesResponseBody) *DescribeGatewayClassesResponse
	GetBody() *DescribeGatewayClassesResponseBody
}

type DescribeGatewayClassesResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewayClassesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewayClassesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayClassesResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewayClassesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewayClassesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewayClassesResponse) GetBody() *DescribeGatewayClassesResponseBody {
	return s.Body
}

func (s *DescribeGatewayClassesResponse) SetHeaders(v map[string]*string) *DescribeGatewayClassesResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewayClassesResponse) SetStatusCode(v int32) *DescribeGatewayClassesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewayClassesResponse) SetBody(v *DescribeGatewayClassesResponseBody) *DescribeGatewayClassesResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewayClassesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

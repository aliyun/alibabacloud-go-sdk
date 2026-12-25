// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayDNSResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewayDNSResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewayDNSResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewayDNSResponseBody) *DescribeGatewayDNSResponse
	GetBody() *DescribeGatewayDNSResponseBody
}

type DescribeGatewayDNSResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewayDNSResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewayDNSResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayDNSResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewayDNSResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewayDNSResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewayDNSResponse) GetBody() *DescribeGatewayDNSResponseBody {
	return s.Body
}

func (s *DescribeGatewayDNSResponse) SetHeaders(v map[string]*string) *DescribeGatewayDNSResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewayDNSResponse) SetStatusCode(v int32) *DescribeGatewayDNSResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewayDNSResponse) SetBody(v *DescribeGatewayDNSResponseBody) *DescribeGatewayDNSResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewayDNSResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

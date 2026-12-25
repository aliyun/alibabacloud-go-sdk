// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewaysResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewaysResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewaysResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewaysResponseBody) *DescribeGatewaysResponse
	GetBody() *DescribeGatewaysResponseBody
}

type DescribeGatewaysResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewaysResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewaysResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaysResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewaysResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewaysResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewaysResponse) GetBody() *DescribeGatewaysResponseBody {
	return s.Body
}

func (s *DescribeGatewaysResponse) SetHeaders(v map[string]*string) *DescribeGatewaysResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewaysResponse) SetStatusCode(v int32) *DescribeGatewaysResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewaysResponse) SetBody(v *DescribeGatewaysResponseBody) *DescribeGatewaysResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewaysResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

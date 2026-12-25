// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayLoggingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewayLoggingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewayLoggingResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewayLoggingResponseBody) *DescribeGatewayLoggingResponse
	GetBody() *DescribeGatewayLoggingResponseBody
}

type DescribeGatewayLoggingResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewayLoggingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewayLoggingResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayLoggingResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewayLoggingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewayLoggingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewayLoggingResponse) GetBody() *DescribeGatewayLoggingResponseBody {
	return s.Body
}

func (s *DescribeGatewayLoggingResponse) SetHeaders(v map[string]*string) *DescribeGatewayLoggingResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewayLoggingResponse) SetStatusCode(v int32) *DescribeGatewayLoggingResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewayLoggingResponse) SetBody(v *DescribeGatewayLoggingResponseBody) *DescribeGatewayLoggingResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewayLoggingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayADInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewayADInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewayADInfoResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewayADInfoResponseBody) *DescribeGatewayADInfoResponse
	GetBody() *DescribeGatewayADInfoResponseBody
}

type DescribeGatewayADInfoResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewayADInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewayADInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayADInfoResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewayADInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewayADInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewayADInfoResponse) GetBody() *DescribeGatewayADInfoResponseBody {
	return s.Body
}

func (s *DescribeGatewayADInfoResponse) SetHeaders(v map[string]*string) *DescribeGatewayADInfoResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewayADInfoResponse) SetStatusCode(v int32) *DescribeGatewayADInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewayADInfoResponse) SetBody(v *DescribeGatewayADInfoResponseBody) *DescribeGatewayADInfoResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewayADInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

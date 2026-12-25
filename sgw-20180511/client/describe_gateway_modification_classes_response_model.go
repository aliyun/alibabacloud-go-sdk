// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayModificationClassesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewayModificationClassesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewayModificationClassesResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewayModificationClassesResponseBody) *DescribeGatewayModificationClassesResponse
	GetBody() *DescribeGatewayModificationClassesResponseBody
}

type DescribeGatewayModificationClassesResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewayModificationClassesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewayModificationClassesResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayModificationClassesResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewayModificationClassesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewayModificationClassesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewayModificationClassesResponse) GetBody() *DescribeGatewayModificationClassesResponseBody {
	return s.Body
}

func (s *DescribeGatewayModificationClassesResponse) SetHeaders(v map[string]*string) *DescribeGatewayModificationClassesResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewayModificationClassesResponse) SetStatusCode(v int32) *DescribeGatewayModificationClassesResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewayModificationClassesResponse) SetBody(v *DescribeGatewayModificationClassesResponseBody) *DescribeGatewayModificationClassesResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewayModificationClassesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

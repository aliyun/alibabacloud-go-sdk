// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayNFSClientsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewayNFSClientsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewayNFSClientsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewayNFSClientsResponseBody) *DescribeGatewayNFSClientsResponse
	GetBody() *DescribeGatewayNFSClientsResponseBody
}

type DescribeGatewayNFSClientsResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewayNFSClientsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewayNFSClientsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayNFSClientsResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewayNFSClientsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewayNFSClientsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewayNFSClientsResponse) GetBody() *DescribeGatewayNFSClientsResponseBody {
	return s.Body
}

func (s *DescribeGatewayNFSClientsResponse) SetHeaders(v map[string]*string) *DescribeGatewayNFSClientsResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewayNFSClientsResponse) SetStatusCode(v int32) *DescribeGatewayNFSClientsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewayNFSClientsResponse) SetBody(v *DescribeGatewayNFSClientsResponseBody) *DescribeGatewayNFSClientsResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewayNFSClientsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

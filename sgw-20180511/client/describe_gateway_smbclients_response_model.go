// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewaySMBClientsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewaySMBClientsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewaySMBClientsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewaySMBClientsResponseBody) *DescribeGatewaySMBClientsResponse
	GetBody() *DescribeGatewaySMBClientsResponseBody
}

type DescribeGatewaySMBClientsResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewaySMBClientsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewaySMBClientsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaySMBClientsResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewaySMBClientsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewaySMBClientsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewaySMBClientsResponse) GetBody() *DescribeGatewaySMBClientsResponseBody {
	return s.Body
}

func (s *DescribeGatewaySMBClientsResponse) SetHeaders(v map[string]*string) *DescribeGatewaySMBClientsResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewaySMBClientsResponse) SetStatusCode(v int32) *DescribeGatewaySMBClientsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewaySMBClientsResponse) SetBody(v *DescribeGatewaySMBClientsResponseBody) *DescribeGatewaySMBClientsResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewaySMBClientsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

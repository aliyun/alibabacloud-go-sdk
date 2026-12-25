// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewaySMBSecurityStrategyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeGatewaySMBSecurityStrategyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeGatewaySMBSecurityStrategyResponse
	GetStatusCode() *int32
	SetBody(v *DescribeGatewaySMBSecurityStrategyResponseBody) *DescribeGatewaySMBSecurityStrategyResponse
	GetBody() *DescribeGatewaySMBSecurityStrategyResponseBody
}

type DescribeGatewaySMBSecurityStrategyResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeGatewaySMBSecurityStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeGatewaySMBSecurityStrategyResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaySMBSecurityStrategyResponse) GoString() string {
	return s.String()
}

func (s *DescribeGatewaySMBSecurityStrategyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeGatewaySMBSecurityStrategyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeGatewaySMBSecurityStrategyResponse) GetBody() *DescribeGatewaySMBSecurityStrategyResponseBody {
	return s.Body
}

func (s *DescribeGatewaySMBSecurityStrategyResponse) SetHeaders(v map[string]*string) *DescribeGatewaySMBSecurityStrategyResponse {
	s.Headers = v
	return s
}

func (s *DescribeGatewaySMBSecurityStrategyResponse) SetStatusCode(v int32) *DescribeGatewaySMBSecurityStrategyResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeGatewaySMBSecurityStrategyResponse) SetBody(v *DescribeGatewaySMBSecurityStrategyResponseBody) *DescribeGatewaySMBSecurityStrategyResponse {
	s.Body = v
	return s
}

func (s *DescribeGatewaySMBSecurityStrategyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

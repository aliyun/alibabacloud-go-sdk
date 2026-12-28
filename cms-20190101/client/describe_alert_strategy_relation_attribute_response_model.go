// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAlertStrategyRelationAttributeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeAlertStrategyRelationAttributeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeAlertStrategyRelationAttributeResponse
	GetStatusCode() *int32
	SetBody(v *DescribeAlertStrategyRelationAttributeResponseBody) *DescribeAlertStrategyRelationAttributeResponse
	GetBody() *DescribeAlertStrategyRelationAttributeResponseBody
}

type DescribeAlertStrategyRelationAttributeResponse struct {
	Headers    map[string]*string                                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeAlertStrategyRelationAttributeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeAlertStrategyRelationAttributeResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeAlertStrategyRelationAttributeResponse) GoString() string {
	return s.String()
}

func (s *DescribeAlertStrategyRelationAttributeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeAlertStrategyRelationAttributeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeAlertStrategyRelationAttributeResponse) GetBody() *DescribeAlertStrategyRelationAttributeResponseBody {
	return s.Body
}

func (s *DescribeAlertStrategyRelationAttributeResponse) SetHeaders(v map[string]*string) *DescribeAlertStrategyRelationAttributeResponse {
	s.Headers = v
	return s
}

func (s *DescribeAlertStrategyRelationAttributeResponse) SetStatusCode(v int32) *DescribeAlertStrategyRelationAttributeResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeAlertStrategyRelationAttributeResponse) SetBody(v *DescribeAlertStrategyRelationAttributeResponseBody) *DescribeAlertStrategyRelationAttributeResponse {
	s.Body = v
	return s
}

func (s *DescribeAlertStrategyRelationAttributeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRecoveryPlanResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeRecoveryPlanResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeRecoveryPlanResponse
	GetStatusCode() *int32
	SetBody(v *DescribeRecoveryPlanResponseBody) *DescribeRecoveryPlanResponse
	GetBody() *DescribeRecoveryPlanResponseBody
}

type DescribeRecoveryPlanResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeRecoveryPlanResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeRecoveryPlanResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoveryPlanResponse) GoString() string {
	return s.String()
}

func (s *DescribeRecoveryPlanResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeRecoveryPlanResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeRecoveryPlanResponse) GetBody() *DescribeRecoveryPlanResponseBody {
	return s.Body
}

func (s *DescribeRecoveryPlanResponse) SetHeaders(v map[string]*string) *DescribeRecoveryPlanResponse {
	s.Headers = v
	return s
}

func (s *DescribeRecoveryPlanResponse) SetStatusCode(v int32) *DescribeRecoveryPlanResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeRecoveryPlanResponse) SetBody(v *DescribeRecoveryPlanResponseBody) *DescribeRecoveryPlanResponse {
	s.Body = v
	return s
}

func (s *DescribeRecoveryPlanResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

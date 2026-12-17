// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMetricUnitListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeMetricUnitListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeMetricUnitListResponse
	GetStatusCode() *int32
	SetBody(v *DescribeMetricUnitListResponseBody) *DescribeMetricUnitListResponse
	GetBody() *DescribeMetricUnitListResponseBody
}

type DescribeMetricUnitListResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeMetricUnitListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeMetricUnitListResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricUnitListResponse) GoString() string {
	return s.String()
}

func (s *DescribeMetricUnitListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeMetricUnitListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeMetricUnitListResponse) GetBody() *DescribeMetricUnitListResponseBody {
	return s.Body
}

func (s *DescribeMetricUnitListResponse) SetHeaders(v map[string]*string) *DescribeMetricUnitListResponse {
	s.Headers = v
	return s
}

func (s *DescribeMetricUnitListResponse) SetStatusCode(v int32) *DescribeMetricUnitListResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeMetricUnitListResponse) SetBody(v *DescribeMetricUnitListResponseBody) *DescribeMetricUnitListResponse {
	s.Body = v
	return s
}

func (s *DescribeMetricUnitListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

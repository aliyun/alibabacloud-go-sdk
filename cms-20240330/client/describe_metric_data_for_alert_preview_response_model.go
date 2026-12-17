// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMetricDataForAlertPreviewResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeMetricDataForAlertPreviewResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeMetricDataForAlertPreviewResponse
	GetStatusCode() *int32
	SetBody(v *DescribeMetricDataForAlertPreviewResponseBody) *DescribeMetricDataForAlertPreviewResponse
	GetBody() *DescribeMetricDataForAlertPreviewResponseBody
}

type DescribeMetricDataForAlertPreviewResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeMetricDataForAlertPreviewResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeMetricDataForAlertPreviewResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricDataForAlertPreviewResponse) GoString() string {
	return s.String()
}

func (s *DescribeMetricDataForAlertPreviewResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeMetricDataForAlertPreviewResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeMetricDataForAlertPreviewResponse) GetBody() *DescribeMetricDataForAlertPreviewResponseBody {
	return s.Body
}

func (s *DescribeMetricDataForAlertPreviewResponse) SetHeaders(v map[string]*string) *DescribeMetricDataForAlertPreviewResponse {
	s.Headers = v
	return s
}

func (s *DescribeMetricDataForAlertPreviewResponse) SetStatusCode(v int32) *DescribeMetricDataForAlertPreviewResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewResponse) SetBody(v *DescribeMetricDataForAlertPreviewResponseBody) *DescribeMetricDataForAlertPreviewResponse {
	s.Body = v
	return s
}

func (s *DescribeMetricDataForAlertPreviewResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

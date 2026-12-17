// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMetricDataForAlertPreviewResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMetricList(v []*DescribeMetricDataForAlertPreviewResponseBodyMetricList) *DescribeMetricDataForAlertPreviewResponseBody
	GetMetricList() []*DescribeMetricDataForAlertPreviewResponseBodyMetricList
	SetPreviewResult(v interface{}) *DescribeMetricDataForAlertPreviewResponseBody
	GetPreviewResult() interface{}
	SetRequestId(v string) *DescribeMetricDataForAlertPreviewResponseBody
	GetRequestId() *string
	SetWarnings(v []*string) *DescribeMetricDataForAlertPreviewResponseBody
	GetWarnings() []*string
}

type DescribeMetricDataForAlertPreviewResponseBody struct {
	// The list of metric data, where each element represents a time series.
	MetricList []*DescribeMetricDataForAlertPreviewResponseBodyMetricList `json:"metricList,omitempty" xml:"metricList,omitempty" type:"Repeated"`
	// The response body of the preview action.
	//
	// example:
	//
	// {"seriesCount":0,"series":[],"totalSeriesCount":0,"truncated":false,"meta":{"aggregateMode":"none"}}
	PreviewResult interface{} `json:"previewResult,omitempty" xml:"previewResult,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0B9377D9-C56B-5C2E-A8A4-************
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of warnings returned by the preview query.
	Warnings []*string `json:"warnings,omitempty" xml:"warnings,omitempty" type:"Repeated"`
}

func (s DescribeMetricDataForAlertPreviewResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricDataForAlertPreviewResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeMetricDataForAlertPreviewResponseBody) GetMetricList() []*DescribeMetricDataForAlertPreviewResponseBodyMetricList {
	return s.MetricList
}

func (s *DescribeMetricDataForAlertPreviewResponseBody) GetPreviewResult() interface{} {
	return s.PreviewResult
}

func (s *DescribeMetricDataForAlertPreviewResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeMetricDataForAlertPreviewResponseBody) GetWarnings() []*string {
	return s.Warnings
}

func (s *DescribeMetricDataForAlertPreviewResponseBody) SetMetricList(v []*DescribeMetricDataForAlertPreviewResponseBodyMetricList) *DescribeMetricDataForAlertPreviewResponseBody {
	s.MetricList = v
	return s
}

func (s *DescribeMetricDataForAlertPreviewResponseBody) SetPreviewResult(v interface{}) *DescribeMetricDataForAlertPreviewResponseBody {
	s.PreviewResult = v
	return s
}

func (s *DescribeMetricDataForAlertPreviewResponseBody) SetRequestId(v string) *DescribeMetricDataForAlertPreviewResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewResponseBody) SetWarnings(v []*string) *DescribeMetricDataForAlertPreviewResponseBody {
	s.Warnings = v
	return s
}

func (s *DescribeMetricDataForAlertPreviewResponseBody) Validate() error {
	if s.MetricList != nil {
		for _, item := range s.MetricList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeMetricDataForAlertPreviewResponseBodyMetricList struct {
	// The set of labels.
	//
	// example:
	//
	// {"gitUID":"25f8bb79a3a90eb06a9ac7fad0c7d380","platform":"github"}
	Labels map[string]interface{} `json:"labels,omitempty" xml:"labels,omitempty"`
	// The list of data points.
	Points []*DescribeMetricDataForAlertPreviewResponseBodyMetricListPoints `json:"points,omitempty" xml:"points,omitempty" type:"Repeated"`
}

func (s DescribeMetricDataForAlertPreviewResponseBodyMetricList) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricDataForAlertPreviewResponseBodyMetricList) GoString() string {
	return s.String()
}

func (s *DescribeMetricDataForAlertPreviewResponseBodyMetricList) GetLabels() map[string]interface{} {
	return s.Labels
}

func (s *DescribeMetricDataForAlertPreviewResponseBodyMetricList) GetPoints() []*DescribeMetricDataForAlertPreviewResponseBodyMetricListPoints {
	return s.Points
}

func (s *DescribeMetricDataForAlertPreviewResponseBodyMetricList) SetLabels(v map[string]interface{}) *DescribeMetricDataForAlertPreviewResponseBodyMetricList {
	s.Labels = v
	return s
}

func (s *DescribeMetricDataForAlertPreviewResponseBodyMetricList) SetPoints(v []*DescribeMetricDataForAlertPreviewResponseBodyMetricListPoints) *DescribeMetricDataForAlertPreviewResponseBodyMetricList {
	s.Points = v
	return s
}

func (s *DescribeMetricDataForAlertPreviewResponseBodyMetricList) Validate() error {
	if s.Points != nil {
		for _, item := range s.Points {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeMetricDataForAlertPreviewResponseBodyMetricListPoints struct {
	// The timestamp of the data point in seconds, returned as a string.
	//
	// example:
	//
	// 1790000007
	T *string `json:"t,omitempty" xml:"t,omitempty"`
	// The value in string format.
	//
	// example:
	//
	// "0.8"
	V *string `json:"v,omitempty" xml:"v,omitempty"`
}

func (s DescribeMetricDataForAlertPreviewResponseBodyMetricListPoints) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricDataForAlertPreviewResponseBodyMetricListPoints) GoString() string {
	return s.String()
}

func (s *DescribeMetricDataForAlertPreviewResponseBodyMetricListPoints) GetT() *string {
	return s.T
}

func (s *DescribeMetricDataForAlertPreviewResponseBodyMetricListPoints) GetV() *string {
	return s.V
}

func (s *DescribeMetricDataForAlertPreviewResponseBodyMetricListPoints) SetT(v string) *DescribeMetricDataForAlertPreviewResponseBodyMetricListPoints {
	s.T = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewResponseBodyMetricListPoints) SetV(v string) *DescribeMetricDataForAlertPreviewResponseBodyMetricListPoints {
	s.V = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewResponseBodyMetricListPoints) Validate() error {
	return dara.Validate(s)
}

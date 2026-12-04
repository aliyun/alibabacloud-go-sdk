// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLLMGatewayMetricsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetGranularity(v string) *ListLLMGatewayMetricsResponseBody
	GetGranularity() *string
	SetMetricItems(v []*ListLLMGatewayMetricsResponseBodyMetricItems) *ListLLMGatewayMetricsResponseBody
	GetMetricItems() []*ListLLMGatewayMetricsResponseBodyMetricItems
	SetMetricType(v string) *ListLLMGatewayMetricsResponseBody
	GetMetricType() *string
	SetRequestId(v string) *ListLLMGatewayMetricsResponseBody
	GetRequestId() *string
}

type ListLLMGatewayMetricsResponseBody struct {
	// The time granularity of the returned metric data.
	//
	// example:
	//
	// minute
	Granularity *string `json:"Granularity,omitempty" xml:"Granularity,omitempty"`
	// The list of metric series. Each element contains the metric key, model name, unit, and list of data points.
	MetricItems []*ListLLMGatewayMetricsResponseBodyMetricItems `json:"MetricItems,omitempty" xml:"MetricItems,omitempty" type:"Repeated"`
	// The metric type for the current request. Valid values: tokenPerMinute, requestPerMinute, errorRequestPerMinute, and timeToFirstToken.
	//
	// example:
	//
	// tokenPerMinute
	MetricType *string `json:"MetricType,omitempty" xml:"MetricType,omitempty"`
	// Id of the request
	//
	// example:
	//
	// ABCDEF77-41B5-5F9E-81E8-93DFDD379024
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListLLMGatewayMetricsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListLLMGatewayMetricsResponseBody) GoString() string {
	return s.String()
}

func (s *ListLLMGatewayMetricsResponseBody) GetGranularity() *string {
	return s.Granularity
}

func (s *ListLLMGatewayMetricsResponseBody) GetMetricItems() []*ListLLMGatewayMetricsResponseBodyMetricItems {
	return s.MetricItems
}

func (s *ListLLMGatewayMetricsResponseBody) GetMetricType() *string {
	return s.MetricType
}

func (s *ListLLMGatewayMetricsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListLLMGatewayMetricsResponseBody) SetGranularity(v string) *ListLLMGatewayMetricsResponseBody {
	s.Granularity = &v
	return s
}

func (s *ListLLMGatewayMetricsResponseBody) SetMetricItems(v []*ListLLMGatewayMetricsResponseBodyMetricItems) *ListLLMGatewayMetricsResponseBody {
	s.MetricItems = v
	return s
}

func (s *ListLLMGatewayMetricsResponseBody) SetMetricType(v string) *ListLLMGatewayMetricsResponseBody {
	s.MetricType = &v
	return s
}

func (s *ListLLMGatewayMetricsResponseBody) SetRequestId(v string) *ListLLMGatewayMetricsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListLLMGatewayMetricsResponseBody) Validate() error {
	if s.MetricItems != nil {
		for _, item := range s.MetricItems {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListLLMGatewayMetricsResponseBodyMetricItems struct {
	// The list of minute-level data points for the metric series.
	DataPoints []*ListLLMGatewayMetricsResponseBodyMetricItemsDataPoints `json:"DataPoints,omitempty" xml:"DataPoints,omitempty" type:"Repeated"`
	// The metric key. For tokenPerMinute, the returned values can be inputTokens, outputTokens, implicitCachedTokens, explicitCachedTokens, and totalTokens. For requestPerMinute, the returned value is requestPerMinute. For errorRequestPerMinute, the returned value is the HTTP status code. For timeToFirstToken, the returned values can be averageTimeToFirstTokenMs, p50TimeToFirstTokenMs, p90TimeToFirstTokenMs, p95TimeToFirstTokenMs, and p99TimeToFirstTokenMs.
	//
	// example:
	//
	// inputTokens
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The name of the model corresponding to the metric series.
	//
	// example:
	//
	// qwen-plus
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The unit of the metric value. The unit is tokens for token usage metrics, count for request and error request metrics, and ms for time to first token metrics.
	//
	// example:
	//
	// tokens
	Unit *string `json:"Unit,omitempty" xml:"Unit,omitempty"`
}

func (s ListLLMGatewayMetricsResponseBodyMetricItems) String() string {
	return dara.Prettify(s)
}

func (s ListLLMGatewayMetricsResponseBodyMetricItems) GoString() string {
	return s.String()
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItems) GetDataPoints() []*ListLLMGatewayMetricsResponseBodyMetricItemsDataPoints {
	return s.DataPoints
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItems) GetKey() *string {
	return s.Key
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItems) GetModel() *string {
	return s.Model
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItems) GetUnit() *string {
	return s.Unit
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItems) SetDataPoints(v []*ListLLMGatewayMetricsResponseBodyMetricItemsDataPoints) *ListLLMGatewayMetricsResponseBodyMetricItems {
	s.DataPoints = v
	return s
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItems) SetKey(v string) *ListLLMGatewayMetricsResponseBodyMetricItems {
	s.Key = &v
	return s
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItems) SetModel(v string) *ListLLMGatewayMetricsResponseBodyMetricItems {
	s.Model = &v
	return s
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItems) SetUnit(v string) *ListLLMGatewayMetricsResponseBodyMetricItems {
	s.Unit = &v
	return s
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItems) Validate() error {
	if s.DataPoints != nil {
		for _, item := range s.DataPoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListLLMGatewayMetricsResponseBodyMetricItemsDataPoints struct {
	// The UNIX timestamp of the minute for the data point, in milliseconds.
	//
	// example:
	//
	// 1779799200000
	Timestamp *int64 `json:"Timestamp,omitempty" xml:"Timestamp,omitempty"`
	// The metric value, returned as a string.
	//
	// example:
	//
	// 16022
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListLLMGatewayMetricsResponseBodyMetricItemsDataPoints) String() string {
	return dara.Prettify(s)
}

func (s ListLLMGatewayMetricsResponseBodyMetricItemsDataPoints) GoString() string {
	return s.String()
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItemsDataPoints) GetTimestamp() *int64 {
	return s.Timestamp
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItemsDataPoints) GetValue() *string {
	return s.Value
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItemsDataPoints) SetTimestamp(v int64) *ListLLMGatewayMetricsResponseBodyMetricItemsDataPoints {
	s.Timestamp = &v
	return s
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItemsDataPoints) SetValue(v string) *ListLLMGatewayMetricsResponseBodyMetricItemsDataPoints {
	s.Value = &v
	return s
}

func (s *ListLLMGatewayMetricsResponseBodyMetricItemsDataPoints) Validate() error {
	return dara.Validate(s)
}

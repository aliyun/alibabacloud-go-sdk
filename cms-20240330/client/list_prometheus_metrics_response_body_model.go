// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPrometheusMetricsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListPrometheusMetricsResponseBody
	GetMaxResults() *int32
	SetPrometheusMetrics(v []*ListPrometheusMetricsResponseBodyPrometheusMetrics) *ListPrometheusMetricsResponseBody
	GetPrometheusMetrics() []*ListPrometheusMetricsResponseBodyPrometheusMetrics
	SetRequestId(v string) *ListPrometheusMetricsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListPrometheusMetricsResponseBody
	GetTotalCount() *int32
}

type ListPrometheusMetricsResponseBody struct {
	// The maximum number of records returned.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The list of metrics.
	PrometheusMetrics []*ListPrometheusMetricsResponseBodyPrometheusMetrics `json:"prometheusMetrics,omitempty" xml:"prometheusMetrics,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 8FDE2569-626B-5176-9844-28877A*****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of metrics.
	//
	// example:
	//
	// 0
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListPrometheusMetricsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListPrometheusMetricsResponseBody) GoString() string {
	return s.String()
}

func (s *ListPrometheusMetricsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListPrometheusMetricsResponseBody) GetPrometheusMetrics() []*ListPrometheusMetricsResponseBodyPrometheusMetrics {
	return s.PrometheusMetrics
}

func (s *ListPrometheusMetricsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListPrometheusMetricsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListPrometheusMetricsResponseBody) SetMaxResults(v int32) *ListPrometheusMetricsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListPrometheusMetricsResponseBody) SetPrometheusMetrics(v []*ListPrometheusMetricsResponseBodyPrometheusMetrics) *ListPrometheusMetricsResponseBody {
	s.PrometheusMetrics = v
	return s
}

func (s *ListPrometheusMetricsResponseBody) SetRequestId(v string) *ListPrometheusMetricsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListPrometheusMetricsResponseBody) SetTotalCount(v int32) *ListPrometheusMetricsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListPrometheusMetricsResponseBody) Validate() error {
	if s.PrometheusMetrics != nil {
		for _, item := range s.PrometheusMetrics {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPrometheusMetricsResponseBodyPrometheusMetrics struct {
	// The number of metrics.
	//
	// example:
	//
	// 14
	Count *string `json:"count,omitempty" xml:"count,omitempty"`
	// The billing type. Valid values: Basic, Custom.
	//
	// example:
	//
	// Basic
	FeeType *string `json:"feeType,omitempty" xml:"feeType,omitempty"`
	// The job to which the metric belongs.
	//
	// example:
	//
	// default
	Job *string `json:"job,omitempty" xml:"job,omitempty"`
	// The metric name.
	//
	// example:
	//
	// pg_ms_memusage_mem_usage
	Metric *string `json:"metric,omitempty" xml:"metric,omitempty"`
	// The percentage of the metric.
	//
	// example:
	//
	// 10%
	Percent *string `json:"percent,omitempty" xml:"percent,omitempty"`
}

func (s ListPrometheusMetricsResponseBodyPrometheusMetrics) String() string {
	return dara.Prettify(s)
}

func (s ListPrometheusMetricsResponseBodyPrometheusMetrics) GoString() string {
	return s.String()
}

func (s *ListPrometheusMetricsResponseBodyPrometheusMetrics) GetCount() *string {
	return s.Count
}

func (s *ListPrometheusMetricsResponseBodyPrometheusMetrics) GetFeeType() *string {
	return s.FeeType
}

func (s *ListPrometheusMetricsResponseBodyPrometheusMetrics) GetJob() *string {
	return s.Job
}

func (s *ListPrometheusMetricsResponseBodyPrometheusMetrics) GetMetric() *string {
	return s.Metric
}

func (s *ListPrometheusMetricsResponseBodyPrometheusMetrics) GetPercent() *string {
	return s.Percent
}

func (s *ListPrometheusMetricsResponseBodyPrometheusMetrics) SetCount(v string) *ListPrometheusMetricsResponseBodyPrometheusMetrics {
	s.Count = &v
	return s
}

func (s *ListPrometheusMetricsResponseBodyPrometheusMetrics) SetFeeType(v string) *ListPrometheusMetricsResponseBodyPrometheusMetrics {
	s.FeeType = &v
	return s
}

func (s *ListPrometheusMetricsResponseBodyPrometheusMetrics) SetJob(v string) *ListPrometheusMetricsResponseBodyPrometheusMetrics {
	s.Job = &v
	return s
}

func (s *ListPrometheusMetricsResponseBodyPrometheusMetrics) SetMetric(v string) *ListPrometheusMetricsResponseBodyPrometheusMetrics {
	s.Metric = &v
	return s
}

func (s *ListPrometheusMetricsResponseBodyPrometheusMetrics) SetPercent(v string) *ListPrometheusMetricsResponseBodyPrometheusMetrics {
	s.Percent = &v
	return s
}

func (s *ListPrometheusMetricsResponseBodyPrometheusMetrics) Validate() error {
	return dara.Validate(s)
}

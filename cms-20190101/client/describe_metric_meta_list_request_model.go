// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMetricMetaListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLabels(v string) *DescribeMetricMetaListRequest
	GetLabels() *string
	SetMetricName(v string) *DescribeMetricMetaListRequest
	GetMetricName() *string
	SetNamespace(v string) *DescribeMetricMetaListRequest
	GetNamespace() *string
	SetPageNumber(v int32) *DescribeMetricMetaListRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeMetricMetaListRequest
	GetPageSize() *int32
}

type DescribeMetricMetaListRequest struct {
	// Filters resources by tag. The value is a JSON string.
	//
	// Format: `[{"name":"Tag key","value":"Tag value"},{"name":"Tag key","value":"Tag value"}]`. The following tags are supported:
	//
	// - metricCategory: the category of the metric.
	//
	// - alertEnable: specifies whether alerts are enabled.
	//
	// - alertUnit: the recommended alert unit.
	//
	// - unitFactor: the unit conversion factor.
	//
	// - minAlertPeriod: the minimum alert period.
	//
	// - productCategory: the category of the service.
	//
	// example:
	//
	// [{"name":"productCategory","value":"kvstore_old"}]
	Labels *string `json:"Labels,omitempty" xml:"Labels,omitempty"`
	// The name of the metric. For more details, see [Cloud service monitoring metrics](https://help.aliyun.com/document_detail/163515.html).
	//
	// example:
	//
	// CPUUtilization
	MetricName *string `json:"MetricName,omitempty" xml:"MetricName,omitempty"`
	// The namespace of the Alibaba Cloud service.
	//
	// For more information about the namespaces of Alibaba Cloud services, see [Cloud service monitoring metrics](https://help.aliyun.com/document_detail/163515.html).
	//
	// example:
	//
	// acs_kvstore
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 30.
	//
	// example:
	//
	// 30
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s DescribeMetricMetaListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricMetaListRequest) GoString() string {
	return s.String()
}

func (s *DescribeMetricMetaListRequest) GetLabels() *string {
	return s.Labels
}

func (s *DescribeMetricMetaListRequest) GetMetricName() *string {
	return s.MetricName
}

func (s *DescribeMetricMetaListRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *DescribeMetricMetaListRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeMetricMetaListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeMetricMetaListRequest) SetLabels(v string) *DescribeMetricMetaListRequest {
	s.Labels = &v
	return s
}

func (s *DescribeMetricMetaListRequest) SetMetricName(v string) *DescribeMetricMetaListRequest {
	s.MetricName = &v
	return s
}

func (s *DescribeMetricMetaListRequest) SetNamespace(v string) *DescribeMetricMetaListRequest {
	s.Namespace = &v
	return s
}

func (s *DescribeMetricMetaListRequest) SetPageNumber(v int32) *DescribeMetricMetaListRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeMetricMetaListRequest) SetPageSize(v int32) *DescribeMetricMetaListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeMetricMetaListRequest) Validate() error {
	return dara.Validate(s)
}

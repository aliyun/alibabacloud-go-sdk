// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMetricLastRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDimensions(v string) *DescribeMetricLastRequest
	GetDimensions() *string
	SetEndTime(v string) *DescribeMetricLastRequest
	GetEndTime() *string
	SetExpress(v string) *DescribeMetricLastRequest
	GetExpress() *string
	SetLength(v string) *DescribeMetricLastRequest
	GetLength() *string
	SetMetricName(v string) *DescribeMetricLastRequest
	GetMetricName() *string
	SetNamespace(v string) *DescribeMetricLastRequest
	GetNamespace() *string
	SetNextToken(v string) *DescribeMetricLastRequest
	GetNextToken() *string
	SetPeriod(v string) *DescribeMetricLastRequest
	GetPeriod() *string
	SetRegionId(v string) *DescribeMetricLastRequest
	GetRegionId() *string
	SetStartTime(v string) *DescribeMetricLastRequest
	GetStartTime() *string
}

type DescribeMetricLastRequest struct {
	// The monitoring dimensions of the specified resources.
	//
	// Format: a set of `key:value` pairs, such as `{"userId":"120886317861****"}` and `{"instanceId":"i-2ze2d6j5uhg20x47****"}`.
	//
	// > A single request supports batch queries for up to 50 instances.
	//
	// example:
	//
	// [{"instanceId":"i-2ze2d6j5uhg20x47****"}]
	Dimensions *string `json:"Dimensions,omitempty" xml:"Dimensions,omitempty"`
	// The end time of the query for the metric.
	//
	// The system automatically limits the start time of the query (the query window size) based on the data precision:
	//
	// 1. Second-level data: The maximum query span is 20 minutes (start time = Max(startTime, EndTime - 20min)).
	//
	// 2. Minute-level data: The maximum query span is 2 hours (start time = Max(startTime, EndTime - 2h)).
	//
	// 3. Hour-level data: The maximum query span is 2 days (start time = Max(startTime, EndTime - 2d)).
	//
	// > If the specified startTime is earlier than the limited time, the system automatically uses the limited time as the actual start time of the query.
	//
	// example:
	//
	// 2019-01-31 10:10:00
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The expression used for real-time computation on existing query results.
	//
	// example:
	//
	// {"groupby":["userId","instanceId"]}
	Express *string `json:"Express,omitempty" xml:"Express,omitempty"`
	// The number of entries to return on each page for a paged query. This parameter is used for paging.
	//
	// Default value: 1000, which means 1,000 entries of monitoring data per page.
	//
	// > The maximum value of Length for a single request is 1440.
	//
	// example:
	//
	// 1000
	Length *string `json:"Length,omitempty" xml:"Length,omitempty"`
	// The name of the metric for the cloud service.
	//
	// For more information about metric names, see [Cloud service monitoring metrics](https://help.aliyun.com/document_detail/163515.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// CPUUtilization
	MetricName *string `json:"MetricName,omitempty" xml:"MetricName,omitempty"`
	// The data namespace of the cloud service.
	//
	// For more information about the data namespaces of cloud services, see [Cloud service monitoring metrics](https://help.aliyun.com/document_detail/163515.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// acs_ecs_dashboard
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	// The pagination token.
	//
	// - If the number of returned results that match the query conditions exceeds the page size, this pagination token is returned.
	//
	// - To obtain the next page of data, use the returned token as a request parameter. Repeat this process until no token is returned, which indicates that all data has been retrieved.
	//
	// example:
	//
	// 15761432850009dd70bb64cff1f0fff6c0b08ffff073be5fb1e785e2b020f7fed9b5e137bd810a6d6cff5ae****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The statistical period of the monitoring data.
	//
	// Valid values: 15, 60, 900, and 3600.
	//
	// Unit: seconds.
	//
	// > - If you do not specify the statistical period, the monitoring data is queried based on the reporting period applied for when the metric was registered.
	//
	//     - The statistical period varies with the metric (`MetricName`) of each cloud service. For more information, see the `Min Periods` column on the **Metric list*	- page of the target cloud service in [Cloud service monitoring metrics](https://help.aliyun.com/document_detail/163515.html).
	//
	// example:
	//
	// 60
	Period   *string `json:"Period,omitempty" xml:"Period,omitempty"`
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The start time.
	//
	// Two formats are supported: 1. UNIX timestamp string in milliseconds, which is the number of milliseconds that have elapsed since 00:00:00 UTC on January 1, 1970; 2. ISO 8601 standard time string in the YYYY-MM-DDThh:mm:ssZ format, in UTC.
	//
	// > The query range uses a left-open and right-closed interval. StartTime cannot be equal to or greater than EndTime, and the interval between them must be less than or equal to 31 days.
	//
	// example:
	//
	// 2019-01-31 10:00:00
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeMetricLastRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricLastRequest) GoString() string {
	return s.String()
}

func (s *DescribeMetricLastRequest) GetDimensions() *string {
	return s.Dimensions
}

func (s *DescribeMetricLastRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeMetricLastRequest) GetExpress() *string {
	return s.Express
}

func (s *DescribeMetricLastRequest) GetLength() *string {
	return s.Length
}

func (s *DescribeMetricLastRequest) GetMetricName() *string {
	return s.MetricName
}

func (s *DescribeMetricLastRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *DescribeMetricLastRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeMetricLastRequest) GetPeriod() *string {
	return s.Period
}

func (s *DescribeMetricLastRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeMetricLastRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeMetricLastRequest) SetDimensions(v string) *DescribeMetricLastRequest {
	s.Dimensions = &v
	return s
}

func (s *DescribeMetricLastRequest) SetEndTime(v string) *DescribeMetricLastRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeMetricLastRequest) SetExpress(v string) *DescribeMetricLastRequest {
	s.Express = &v
	return s
}

func (s *DescribeMetricLastRequest) SetLength(v string) *DescribeMetricLastRequest {
	s.Length = &v
	return s
}

func (s *DescribeMetricLastRequest) SetMetricName(v string) *DescribeMetricLastRequest {
	s.MetricName = &v
	return s
}

func (s *DescribeMetricLastRequest) SetNamespace(v string) *DescribeMetricLastRequest {
	s.Namespace = &v
	return s
}

func (s *DescribeMetricLastRequest) SetNextToken(v string) *DescribeMetricLastRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeMetricLastRequest) SetPeriod(v string) *DescribeMetricLastRequest {
	s.Period = &v
	return s
}

func (s *DescribeMetricLastRequest) SetRegionId(v string) *DescribeMetricLastRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeMetricLastRequest) SetStartTime(v string) *DescribeMetricLastRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeMetricLastRequest) Validate() error {
	return dara.Validate(s)
}

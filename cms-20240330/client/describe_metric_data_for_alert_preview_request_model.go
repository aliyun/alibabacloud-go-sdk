// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMetricDataForAlertPreviewRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComparator(v string) *DescribeMetricDataForAlertPreviewRequest
	GetComparator() *string
	SetConditionConfig(v string) *DescribeMetricDataForAlertPreviewRequest
	GetConditionConfig() *string
	SetDatasource(v string) *DescribeMetricDataForAlertPreviewRequest
	GetDatasource() *string
	SetDatasourceConfig(v string) *DescribeMetricDataForAlertPreviewRequest
	GetDatasourceConfig() *string
	SetDirection(v string) *DescribeMetricDataForAlertPreviewRequest
	GetDirection() *string
	SetEndTime(v int64) *DescribeMetricDataForAlertPreviewRequest
	GetEndTime() *int64
	SetForecastHorizonSecs(v int32) *DescribeMetricDataForAlertPreviewRequest
	GetForecastHorizonSecs() *int32
	SetLimit(v int32) *DescribeMetricDataForAlertPreviewRequest
	GetLimit() *int32
	SetPreviewAction(v string) *DescribeMetricDataForAlertPreviewRequest
	GetPreviewAction() *string
	SetQuery(v string) *DescribeMetricDataForAlertPreviewRequest
	GetQuery() *string
	SetQueryConfig(v string) *DescribeMetricDataForAlertPreviewRequest
	GetQueryConfig() *string
	SetQueryIndex(v int32) *DescribeMetricDataForAlertPreviewRequest
	GetQueryIndex() *int32
	SetStartTime(v int64) *DescribeMetricDataForAlertPreviewRequest
	GetStartTime() *int64
	SetThreshold(v float64) *DescribeMetricDataForAlertPreviewRequest
	GetThreshold() *float64
	SetWorkspace(v string) *DescribeMetricDataForAlertPreviewRequest
	GetWorkspace() *string
}

type DescribeMetricDataForAlertPreviewRequest struct {
	// The comparison direction.
	//
	// example:
	//
	// gt
	Comparator *string `json:"comparator,omitempty" xml:"comparator,omitempty"`
	// The detection condition configuration (V2, recommended).
	//
	// example:
	//
	// {"type":"APM_SIMPLE_CONDITION","operator":"GT","aggregate":"AVG","thresholdList":[{"severity":"CRITICAL","threshold":1000}]}
	ConditionConfig *string `json:"conditionConfig,omitempty" xml:"conditionConfig,omitempty"`
	// The applicable data source types: APM_DS and PROMETHEUS_DS.
	//
	// example:
	//
	// {"type":"PROMETHEUS_DS","regionId":"cn-hangzhou","instanceId":"prom-xxxxxxx"}
	Datasource *string `json:"datasource,omitempty" xml:"datasource,omitempty"`
	// The datasource config (V2, recommended).
	//
	// example:
	//
	// {"type":"APM","regionId":"cn-hangzhou"}
	DatasourceConfig *string `json:"datasourceConfig,omitempty" xml:"datasourceConfig,omitempty"`
	// The threshold direction.
	//
	// example:
	//
	// upper
	Direction *string `json:"direction,omitempty" xml:"direction,omitempty"`
	// The end timestamp of the query.
	//
	// example:
	//
	// 1790000187
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The forecast horizon in seconds for the baseline preview.
	//
	// example:
	//
	// 21600
	ForecastHorizonSecs *int32 `json:"forecastHorizonSecs,omitempty" xml:"forecastHorizonSecs,omitempty"`
	// The maximum number of time series returned during a standard curve preview.
	//
	// example:
	//
	// 20
	Limit *int32 `json:"limit,omitempty" xml:"limit,omitempty"`
	// The preview action.
	//
	// example:
	//
	// alertCountPreview
	PreviewAction *string `json:"previewAction,omitempty" xml:"previewAction,omitempty"`
	// The PromQL or custom query statement used to retrieve metric data.
	//
	// example:
	//
	// {"type":"PROMQL_QUERY","expr":"sum(rate(container_cpu_usage_seconds_total[5m])) by (pod_name)","checkAfterDataComplete":true,"duration":60}
	Query *string `json:"query,omitempty" xml:"query,omitempty"`
	// The query configuration (V2, recommended).
	//
	// example:
	//
	// {"type":"APM_MULTI_QUERY","serviceIdList":["svc-001"],"measureList":[{"measureCode":"responseTime","windowSecs":60,"groupBy":["serviceName","endpoint"]}]}
	QueryConfig *string `json:"queryConfig,omitempty" xml:"queryConfig,omitempty"`
	// The index of the multi-subquery.
	//
	// example:
	//
	// 0
	QueryIndex *int32 `json:"queryIndex,omitempty" xml:"queryIndex,omitempty"`
	// The start timestamp of the query.
	//
	// example:
	//
	// 1790000007
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The playback threshold.
	//
	// example:
	//
	// 1000
	Threshold *float64 `json:"threshold,omitempty" xml:"threshold,omitempty"`
	// The workspace.
	//
	// example:
	//
	// default-cms-1654218***343050-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s DescribeMetricDataForAlertPreviewRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricDataForAlertPreviewRequest) GoString() string {
	return s.String()
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetComparator() *string {
	return s.Comparator
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetConditionConfig() *string {
	return s.ConditionConfig
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetDatasource() *string {
	return s.Datasource
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetDatasourceConfig() *string {
	return s.DatasourceConfig
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetDirection() *string {
	return s.Direction
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetForecastHorizonSecs() *int32 {
	return s.ForecastHorizonSecs
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetPreviewAction() *string {
	return s.PreviewAction
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetQuery() *string {
	return s.Query
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetQueryConfig() *string {
	return s.QueryConfig
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetQueryIndex() *int32 {
	return s.QueryIndex
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetThreshold() *float64 {
	return s.Threshold
}

func (s *DescribeMetricDataForAlertPreviewRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetComparator(v string) *DescribeMetricDataForAlertPreviewRequest {
	s.Comparator = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetConditionConfig(v string) *DescribeMetricDataForAlertPreviewRequest {
	s.ConditionConfig = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetDatasource(v string) *DescribeMetricDataForAlertPreviewRequest {
	s.Datasource = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetDatasourceConfig(v string) *DescribeMetricDataForAlertPreviewRequest {
	s.DatasourceConfig = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetDirection(v string) *DescribeMetricDataForAlertPreviewRequest {
	s.Direction = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetEndTime(v int64) *DescribeMetricDataForAlertPreviewRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetForecastHorizonSecs(v int32) *DescribeMetricDataForAlertPreviewRequest {
	s.ForecastHorizonSecs = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetLimit(v int32) *DescribeMetricDataForAlertPreviewRequest {
	s.Limit = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetPreviewAction(v string) *DescribeMetricDataForAlertPreviewRequest {
	s.PreviewAction = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetQuery(v string) *DescribeMetricDataForAlertPreviewRequest {
	s.Query = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetQueryConfig(v string) *DescribeMetricDataForAlertPreviewRequest {
	s.QueryConfig = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetQueryIndex(v int32) *DescribeMetricDataForAlertPreviewRequest {
	s.QueryIndex = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetStartTime(v int64) *DescribeMetricDataForAlertPreviewRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetThreshold(v float64) *DescribeMetricDataForAlertPreviewRequest {
	s.Threshold = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) SetWorkspace(v string) *DescribeMetricDataForAlertPreviewRequest {
	s.Workspace = &v
	return s
}

func (s *DescribeMetricDataForAlertPreviewRequest) Validate() error {
	return dara.Validate(s)
}

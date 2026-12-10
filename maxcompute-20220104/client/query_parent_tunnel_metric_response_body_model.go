// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryParentTunnelMetricResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *QueryParentTunnelMetricResponseBodyData) *QueryParentTunnelMetricResponseBody
	GetData() *QueryParentTunnelMetricResponseBodyData
	SetErrorCode(v string) *QueryParentTunnelMetricResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *QueryParentTunnelMetricResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *QueryParentTunnelMetricResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *QueryParentTunnelMetricResponseBody
	GetRequestId() *string
}

type QueryParentTunnelMetricResponseBody struct {
	// The level-1 Tunnel slot metrics and their time series data.
	Data *QueryParentTunnelMetricResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// InvalidArgument
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the API request. You can provide this identifier when troubleshooting call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QueryParentTunnelMetricResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryParentTunnelMetricResponseBody) GoString() string {
	return s.String()
}

func (s *QueryParentTunnelMetricResponseBody) GetData() *QueryParentTunnelMetricResponseBodyData {
	return s.Data
}

func (s *QueryParentTunnelMetricResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *QueryParentTunnelMetricResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *QueryParentTunnelMetricResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *QueryParentTunnelMetricResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryParentTunnelMetricResponseBody) SetData(v *QueryParentTunnelMetricResponseBodyData) *QueryParentTunnelMetricResponseBody {
	s.Data = v
	return s
}

func (s *QueryParentTunnelMetricResponseBody) SetErrorCode(v string) *QueryParentTunnelMetricResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *QueryParentTunnelMetricResponseBody) SetErrorMsg(v string) *QueryParentTunnelMetricResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *QueryParentTunnelMetricResponseBody) SetHttpCode(v int32) *QueryParentTunnelMetricResponseBody {
	s.HttpCode = &v
	return s
}

func (s *QueryParentTunnelMetricResponseBody) SetRequestId(v string) *QueryParentTunnelMetricResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryParentTunnelMetricResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryParentTunnelMetricResponseBodyData struct {
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This field is not populated by this operation.
	//
	// example:
	//
	// null
	Category *string `json:"category,omitempty" xml:"category,omitempty"`
	// The metric time series grouped by dimension. An empty array is returned if no data is found.
	Metrics []*QueryParentTunnelMetricResponseBodyDataMetrics `json:"metrics,omitempty" xml:"metrics,omitempty" type:"Repeated"`
	// The name of the requested metric.
	//
	// example:
	//
	// slot_usage
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The actual sampling interval used, in seconds.
	//
	// example:
	//
	// 60
	Period *int64 `json:"period,omitempty" xml:"period,omitempty"`
}

func (s QueryParentTunnelMetricResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryParentTunnelMetricResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryParentTunnelMetricResponseBodyData) GetCategory() *string {
	return s.Category
}

func (s *QueryParentTunnelMetricResponseBodyData) GetMetrics() []*QueryParentTunnelMetricResponseBodyDataMetrics {
	return s.Metrics
}

func (s *QueryParentTunnelMetricResponseBodyData) GetName() *string {
	return s.Name
}

func (s *QueryParentTunnelMetricResponseBodyData) GetPeriod() *int64 {
	return s.Period
}

func (s *QueryParentTunnelMetricResponseBodyData) SetCategory(v string) *QueryParentTunnelMetricResponseBodyData {
	s.Category = &v
	return s
}

func (s *QueryParentTunnelMetricResponseBodyData) SetMetrics(v []*QueryParentTunnelMetricResponseBodyDataMetrics) *QueryParentTunnelMetricResponseBodyData {
	s.Metrics = v
	return s
}

func (s *QueryParentTunnelMetricResponseBodyData) SetName(v string) *QueryParentTunnelMetricResponseBodyData {
	s.Name = &v
	return s
}

func (s *QueryParentTunnelMetricResponseBodyData) SetPeriod(v int64) *QueryParentTunnelMetricResponseBodyData {
	s.Period = &v
	return s
}

func (s *QueryParentTunnelMetricResponseBodyData) Validate() error {
	if s.Metrics != nil {
		for _, item := range s.Metrics {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QueryParentTunnelMetricResponseBodyDataMetrics struct {
	// The dimension label of the time series. The actual key name varies depending on the grouping method.
	//
	// example:
	//
	// {"quota":"default"}
	Metric map[string]*string `json:"metric,omitempty" xml:"metric,omitempty"`
	// The list of time series data points. Each point contains a timestamp and a slot metric value in sequence.
	Values [][]*float64 `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s QueryParentTunnelMetricResponseBodyDataMetrics) String() string {
	return dara.Prettify(s)
}

func (s QueryParentTunnelMetricResponseBodyDataMetrics) GoString() string {
	return s.String()
}

func (s *QueryParentTunnelMetricResponseBodyDataMetrics) GetMetric() map[string]*string {
	return s.Metric
}

func (s *QueryParentTunnelMetricResponseBodyDataMetrics) GetValues() [][]*float64 {
	return s.Values
}

func (s *QueryParentTunnelMetricResponseBodyDataMetrics) SetMetric(v map[string]*string) *QueryParentTunnelMetricResponseBodyDataMetrics {
	s.Metric = v
	return s
}

func (s *QueryParentTunnelMetricResponseBodyDataMetrics) SetValues(v [][]*float64) *QueryParentTunnelMetricResponseBodyDataMetrics {
	s.Values = v
	return s
}

func (s *QueryParentTunnelMetricResponseBodyDataMetrics) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEcsQuotaUsageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetEcsQuotaUsageResponseBodyData) *GetEcsQuotaUsageResponseBody
	GetData() *GetEcsQuotaUsageResponseBodyData
	SetErrorCode(v string) *GetEcsQuotaUsageResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetEcsQuotaUsageResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetEcsQuotaUsageResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetEcsQuotaUsageResponseBody
	GetRequestId() *string
}

type GetEcsQuotaUsageResponseBody struct {
	// The metric data and chart configurations for ECS quota usage.
	Data *GetEcsQuotaUsageResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the call fails.
	//
	// example:
	//
	// InvalidParameter
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID. You can use this ID to locate server call logs.
	//
	// example:
	//
	// EFAB5AA9-394A-5B28-81FB-A32F03C4DD13
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetEcsQuotaUsageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetEcsQuotaUsageResponseBody) GoString() string {
	return s.String()
}

func (s *GetEcsQuotaUsageResponseBody) GetData() *GetEcsQuotaUsageResponseBodyData {
	return s.Data
}

func (s *GetEcsQuotaUsageResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetEcsQuotaUsageResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetEcsQuotaUsageResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetEcsQuotaUsageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetEcsQuotaUsageResponseBody) SetData(v *GetEcsQuotaUsageResponseBodyData) *GetEcsQuotaUsageResponseBody {
	s.Data = v
	return s
}

func (s *GetEcsQuotaUsageResponseBody) SetErrorCode(v string) *GetEcsQuotaUsageResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetEcsQuotaUsageResponseBody) SetErrorMsg(v string) *GetEcsQuotaUsageResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetEcsQuotaUsageResponseBody) SetHttpCode(v int32) *GetEcsQuotaUsageResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetEcsQuotaUsageResponseBody) SetRequestId(v string) *GetEcsQuotaUsageResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetEcsQuotaUsageResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetEcsQuotaUsageResponseBodyData struct {
	// The time series of ECS quota usage, including the sampling time and the corresponding planned and actual resource usage.
	//
	// example:
	//
	// {"timestamps":[1726790400000],"planCount":[16],"runningCount":[12],"planCountMem":[64],"runningCountMem":[48]}
	Metrics map[string]interface{} `json:"metrics,omitempty" xml:"metrics,omitempty"`
	// The chart configurations used to display CPU and memory usage.
	Plot []*GetEcsQuotaUsageResponseBodyDataPlot `json:"plot,omitempty" xml:"plot,omitempty" type:"Repeated"`
}

func (s GetEcsQuotaUsageResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetEcsQuotaUsageResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetEcsQuotaUsageResponseBodyData) GetMetrics() map[string]interface{} {
	return s.Metrics
}

func (s *GetEcsQuotaUsageResponseBodyData) GetPlot() []*GetEcsQuotaUsageResponseBodyDataPlot {
	return s.Plot
}

func (s *GetEcsQuotaUsageResponseBodyData) SetMetrics(v map[string]interface{}) *GetEcsQuotaUsageResponseBodyData {
	s.Metrics = v
	return s
}

func (s *GetEcsQuotaUsageResponseBodyData) SetPlot(v []*GetEcsQuotaUsageResponseBodyDataPlot) *GetEcsQuotaUsageResponseBodyData {
	s.Plot = v
	return s
}

func (s *GetEcsQuotaUsageResponseBodyData) Validate() error {
	if s.Plot != nil {
		for _, item := range s.Plot {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetEcsQuotaUsageResponseBodyDataPlot struct {
	// The title of the chart.
	//
	// example:
	//
	// CPU resources
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The resource type of the chart. Valid values: cpu (CPU) and memory (memory).
	//
	// example:
	//
	// cpu
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The name of the metric displayed in the chart.
	YAxis []*string `json:"yAxis,omitempty" xml:"yAxis,omitempty" type:"Repeated"`
}

func (s GetEcsQuotaUsageResponseBodyDataPlot) String() string {
	return dara.Prettify(s)
}

func (s GetEcsQuotaUsageResponseBodyDataPlot) GoString() string {
	return s.String()
}

func (s *GetEcsQuotaUsageResponseBodyDataPlot) GetTitle() *string {
	return s.Title
}

func (s *GetEcsQuotaUsageResponseBodyDataPlot) GetType() *string {
	return s.Type
}

func (s *GetEcsQuotaUsageResponseBodyDataPlot) GetYAxis() []*string {
	return s.YAxis
}

func (s *GetEcsQuotaUsageResponseBodyDataPlot) SetTitle(v string) *GetEcsQuotaUsageResponseBodyDataPlot {
	s.Title = &v
	return s
}

func (s *GetEcsQuotaUsageResponseBodyDataPlot) SetType(v string) *GetEcsQuotaUsageResponseBodyDataPlot {
	s.Type = &v
	return s
}

func (s *GetEcsQuotaUsageResponseBodyDataPlot) SetYAxis(v []*string) *GetEcsQuotaUsageResponseBodyDataPlot {
	s.YAxis = v
	return s
}

func (s *GetEcsQuotaUsageResponseBodyDataPlot) Validate() error {
	return dara.Validate(s)
}

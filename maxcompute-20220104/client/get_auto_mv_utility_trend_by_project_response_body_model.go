// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvUtilityTrendByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAutoMvUtilityTrendByProjectResponseBodyData) *GetAutoMvUtilityTrendByProjectResponseBody
	GetData() *GetAutoMvUtilityTrendByProjectResponseBodyData
	SetErrorCode(v string) *GetAutoMvUtilityTrendByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetAutoMvUtilityTrendByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetAutoMvUtilityTrendByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetAutoMvUtilityTrendByProjectResponseBody
	GetRequestId() *string
}

type GetAutoMvUtilityTrendByProjectResponseBody struct {
	// The metric time series and related projects.
	Data *GetAutoMvUtilityTrendByProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. Provide this identifier when troubleshooting API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetAutoMvUtilityTrendByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityTrendByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityTrendByProjectResponseBody) GetData() *GetAutoMvUtilityTrendByProjectResponseBodyData {
	return s.Data
}

func (s *GetAutoMvUtilityTrendByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetAutoMvUtilityTrendByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetAutoMvUtilityTrendByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetAutoMvUtilityTrendByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAutoMvUtilityTrendByProjectResponseBody) SetData(v *GetAutoMvUtilityTrendByProjectResponseBodyData) *GetAutoMvUtilityTrendByProjectResponseBody {
	s.Data = v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectResponseBody) SetErrorCode(v string) *GetAutoMvUtilityTrendByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectResponseBody) SetErrorMsg(v string) *GetAutoMvUtilityTrendByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectResponseBody) SetHttpCode(v int32) *GetAutoMvUtilityTrendByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectResponseBody) SetRequestId(v string) *GetAutoMvUtilityTrendByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAutoMvUtilityTrendByProjectResponseBodyData struct {
	// The mapping of metrics aggregated by day. The key is the UNIX timestamp in seconds for the statistical day, and the value is the daily metric or cumulative value.
	//
	// example:
	//
	// {"1767225600":12}
	Data map[string]*float64 `json:"data,omitempty" xml:"data,omitempty"`
	// Indicates whether cumulative display is selected for the request. For costStorage, daily values are always returned.
	IsAccumulate *bool `json:"isAccumulate,omitempty" xml:"isAccumulate,omitempty"`
	// The list of projects. A tenant-level query returns the ranking of projects related to the metrics. If a specific project is specified, only that project is returned.
	Projects []*string `json:"projects,omitempty" xml:"projects,omitempty" type:"Repeated"`
	// The trend metric used for the query.
	//
	// example:
	//
	// count
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The unit of the metric value. Capacity units are used for compute and storage volumes, and currency is used for costs. This field may be omitted for other metrics.
	//
	// example:
	//
	// GB
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty"`
}

func (s GetAutoMvUtilityTrendByProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityTrendByProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityTrendByProjectResponseBodyData) GetData() map[string]*float64 {
	return s.Data
}

func (s *GetAutoMvUtilityTrendByProjectResponseBodyData) GetIsAccumulate() *bool {
	return s.IsAccumulate
}

func (s *GetAutoMvUtilityTrendByProjectResponseBodyData) GetProjects() []*string {
	return s.Projects
}

func (s *GetAutoMvUtilityTrendByProjectResponseBodyData) GetType() *string {
	return s.Type
}

func (s *GetAutoMvUtilityTrendByProjectResponseBodyData) GetUnit() *string {
	return s.Unit
}

func (s *GetAutoMvUtilityTrendByProjectResponseBodyData) SetData(v map[string]*float64) *GetAutoMvUtilityTrendByProjectResponseBodyData {
	s.Data = v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectResponseBodyData) SetIsAccumulate(v bool) *GetAutoMvUtilityTrendByProjectResponseBodyData {
	s.IsAccumulate = &v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectResponseBodyData) SetProjects(v []*string) *GetAutoMvUtilityTrendByProjectResponseBodyData {
	s.Projects = v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectResponseBodyData) SetType(v string) *GetAutoMvUtilityTrendByProjectResponseBodyData {
	s.Type = &v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectResponseBodyData) SetUnit(v string) *GetAutoMvUtilityTrendByProjectResponseBodyData {
	s.Unit = &v
	return s
}

func (s *GetAutoMvUtilityTrendByProjectResponseBodyData) Validate() error {
	return dara.Validate(s)
}

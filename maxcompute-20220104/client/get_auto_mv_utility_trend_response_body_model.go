// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvUtilityTrendResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAutoMvUtilityTrendResponseBodyData) *GetAutoMvUtilityTrendResponseBody
	GetData() *GetAutoMvUtilityTrendResponseBodyData
	SetErrorCode(v string) *GetAutoMvUtilityTrendResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetAutoMvUtilityTrendResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetAutoMvUtilityTrendResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetAutoMvUtilityTrendResponseBody
	GetRequestId() *string
}

type GetAutoMvUtilityTrendResponseBody struct {
	// The metric time series and related projects.
	Data *GetAutoMvUtilityTrendResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. Provide this identifier when troubleshooting call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetAutoMvUtilityTrendResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityTrendResponseBody) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityTrendResponseBody) GetData() *GetAutoMvUtilityTrendResponseBodyData {
	return s.Data
}

func (s *GetAutoMvUtilityTrendResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetAutoMvUtilityTrendResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetAutoMvUtilityTrendResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetAutoMvUtilityTrendResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAutoMvUtilityTrendResponseBody) SetData(v *GetAutoMvUtilityTrendResponseBodyData) *GetAutoMvUtilityTrendResponseBody {
	s.Data = v
	return s
}

func (s *GetAutoMvUtilityTrendResponseBody) SetErrorCode(v string) *GetAutoMvUtilityTrendResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetAutoMvUtilityTrendResponseBody) SetErrorMsg(v string) *GetAutoMvUtilityTrendResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetAutoMvUtilityTrendResponseBody) SetHttpCode(v int32) *GetAutoMvUtilityTrendResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetAutoMvUtilityTrendResponseBody) SetRequestId(v string) *GetAutoMvUtilityTrendResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAutoMvUtilityTrendResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAutoMvUtilityTrendResponseBodyData struct {
	// The mapping of metrics aggregated by day. The key is the UNIX timestamp in seconds for the statistical day, and the value is the daily metric or cumulative value.
	//
	// example:
	//
	// {"1767225600":12}
	Data map[string]*float64 `json:"data,omitempty" xml:"data,omitempty"`
	// Indicates whether cumulative display is selected for the request. Daily values are always returned for costStorage.
	IsAccumulate *bool `json:"isAccumulate,omitempty" xml:"isAccumulate,omitempty"`
	// The list of projects. A tenant-level query returns the ranking of projects related to the metrics, whereas a project-specific query returns the specified project.
	Projects []*string `json:"projects,omitempty" xml:"projects,omitempty" type:"Repeated"`
	// The trend metric used in the query.
	//
	// example:
	//
	// count
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The unit of the metric value. Capacity units are used for computation and storage volumes, and currency is used for costs. This field may be omitted for other metrics.
	//
	// example:
	//
	// GB
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty"`
}

func (s GetAutoMvUtilityTrendResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityTrendResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityTrendResponseBodyData) GetData() map[string]*float64 {
	return s.Data
}

func (s *GetAutoMvUtilityTrendResponseBodyData) GetIsAccumulate() *bool {
	return s.IsAccumulate
}

func (s *GetAutoMvUtilityTrendResponseBodyData) GetProjects() []*string {
	return s.Projects
}

func (s *GetAutoMvUtilityTrendResponseBodyData) GetType() *string {
	return s.Type
}

func (s *GetAutoMvUtilityTrendResponseBodyData) GetUnit() *string {
	return s.Unit
}

func (s *GetAutoMvUtilityTrendResponseBodyData) SetData(v map[string]*float64) *GetAutoMvUtilityTrendResponseBodyData {
	s.Data = v
	return s
}

func (s *GetAutoMvUtilityTrendResponseBodyData) SetIsAccumulate(v bool) *GetAutoMvUtilityTrendResponseBodyData {
	s.IsAccumulate = &v
	return s
}

func (s *GetAutoMvUtilityTrendResponseBodyData) SetProjects(v []*string) *GetAutoMvUtilityTrendResponseBodyData {
	s.Projects = v
	return s
}

func (s *GetAutoMvUtilityTrendResponseBodyData) SetType(v string) *GetAutoMvUtilityTrendResponseBodyData {
	s.Type = &v
	return s
}

func (s *GetAutoMvUtilityTrendResponseBodyData) SetUnit(v string) *GetAutoMvUtilityTrendResponseBodyData {
	s.Unit = &v
	return s
}

func (s *GetAutoMvUtilityTrendResponseBodyData) Validate() error {
	return dara.Validate(s)
}

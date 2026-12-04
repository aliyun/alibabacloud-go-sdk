// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterEstimatedUtilityByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) *GetAutoClusterEstimatedUtilityByProjectResponseBody
	GetData() *GetAutoClusterEstimatedUtilityByProjectResponseBodyData
	SetErrorCode(v string) *GetAutoClusterEstimatedUtilityByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetAutoClusterEstimatedUtilityByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetAutoClusterEstimatedUtilityByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetAutoClusterEstimatedUtilityByProjectResponseBody
	GetRequestId() *string
}

type GetAutoClusterEstimatedUtilityByProjectResponseBody struct {
	// The query results for the estimated benefits of automatic clustering for the project.
	Data *GetAutoClusterEstimatedUtilityByProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetAutoClusterEstimatedUtilityByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterEstimatedUtilityByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBody) GetData() *GetAutoClusterEstimatedUtilityByProjectResponseBodyData {
	return s.Data
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBody) SetData(v *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) *GetAutoClusterEstimatedUtilityByProjectResponseBody {
	s.Data = v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBody) SetErrorCode(v string) *GetAutoClusterEstimatedUtilityByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBody) SetErrorMsg(v string) *GetAutoClusterEstimatedUtilityByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBody) SetHttpCode(v int32) *GetAutoClusterEstimatedUtilityByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBody) SetRequestId(v string) *GetAutoClusterEstimatedUtilityByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAutoClusterEstimatedUtilityByProjectResponseBodyData struct {
	// The number of job instances that meet the current conditions and are estimated to benefit from clustering optimization.
	//
	// example:
	//
	// 12
	BenefitJobCount *int64 `json:"benefitJobCount,omitempty" xml:"benefitJobCount,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 48.5
	CuUsage *float64 `json:"cuUsage,omitempty" xml:"cuUsage,omitempty"`
	// The actual date of the analysis batch used to aggregate the estimated benefits, in the yyyyMMdd format.
	//
	// example:
	//
	// 20251123
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 8.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The total estimated volume of saved shuffle data for the job instances that meet the conditions, in GB.
	//
	// example:
	//
	// 9.75
	SavedShuffle *float64 `json:"savedShuffle,omitempty" xml:"savedShuffle,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 15.5
	SavedTime *float64 `json:"savedTime,omitempty" xml:"savedTime,omitempty"`
}

func (s GetAutoClusterEstimatedUtilityByProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterEstimatedUtilityByProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) GetBenefitJobCount() *int64 {
	return s.BenefitJobCount
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) GetCuUsage() *float64 {
	return s.CuUsage
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) GetDate() *string {
	return s.Date
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) GetSavedShuffle() *float64 {
	return s.SavedShuffle
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) SetBenefitJobCount(v int64) *GetAutoClusterEstimatedUtilityByProjectResponseBodyData {
	s.BenefitJobCount = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) SetCuUsage(v float64) *GetAutoClusterEstimatedUtilityByProjectResponseBodyData {
	s.CuUsage = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) SetDate(v string) *GetAutoClusterEstimatedUtilityByProjectResponseBodyData {
	s.Date = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) SetSavedCu(v float64) *GetAutoClusterEstimatedUtilityByProjectResponseBodyData {
	s.SavedCu = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) SetSavedShuffle(v float64) *GetAutoClusterEstimatedUtilityByProjectResponseBodyData {
	s.SavedShuffle = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) SetSavedTime(v float64) *GetAutoClusterEstimatedUtilityByProjectResponseBodyData {
	s.SavedTime = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectResponseBodyData) Validate() error {
	return dara.Validate(s)
}

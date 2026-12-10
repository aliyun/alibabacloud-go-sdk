// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterEstimatedUtilityResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAutoClusterEstimatedUtilityResponseBodyData) *GetAutoClusterEstimatedUtilityResponseBody
	GetData() *GetAutoClusterEstimatedUtilityResponseBodyData
	SetErrorCode(v string) *GetAutoClusterEstimatedUtilityResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetAutoClusterEstimatedUtilityResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetAutoClusterEstimatedUtilityResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetAutoClusterEstimatedUtilityResponseBody
	GetRequestId() *string
}

type GetAutoClusterEstimatedUtilityResponseBody struct {
	// The result of the query on the estimated benefits of auto-clustering for the tenant.
	Data *GetAutoClusterEstimatedUtilityResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetAutoClusterEstimatedUtilityResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterEstimatedUtilityResponseBody) GoString() string {
	return s.String()
}

func (s *GetAutoClusterEstimatedUtilityResponseBody) GetData() *GetAutoClusterEstimatedUtilityResponseBodyData {
	return s.Data
}

func (s *GetAutoClusterEstimatedUtilityResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetAutoClusterEstimatedUtilityResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetAutoClusterEstimatedUtilityResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetAutoClusterEstimatedUtilityResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAutoClusterEstimatedUtilityResponseBody) SetData(v *GetAutoClusterEstimatedUtilityResponseBodyData) *GetAutoClusterEstimatedUtilityResponseBody {
	s.Data = v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponseBody) SetErrorCode(v string) *GetAutoClusterEstimatedUtilityResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponseBody) SetErrorMsg(v string) *GetAutoClusterEstimatedUtilityResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponseBody) SetHttpCode(v int32) *GetAutoClusterEstimatedUtilityResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponseBody) SetRequestId(v string) *GetAutoClusterEstimatedUtilityResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAutoClusterEstimatedUtilityResponseBodyData struct {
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
	// The total estimated volume of shuffle data that can be saved by the eligible job instances, in GB.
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

func (s GetAutoClusterEstimatedUtilityResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterEstimatedUtilityResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAutoClusterEstimatedUtilityResponseBodyData) GetBenefitJobCount() *int64 {
	return s.BenefitJobCount
}

func (s *GetAutoClusterEstimatedUtilityResponseBodyData) GetCuUsage() *float64 {
	return s.CuUsage
}

func (s *GetAutoClusterEstimatedUtilityResponseBodyData) GetDate() *string {
	return s.Date
}

func (s *GetAutoClusterEstimatedUtilityResponseBodyData) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *GetAutoClusterEstimatedUtilityResponseBodyData) GetSavedShuffle() *float64 {
	return s.SavedShuffle
}

func (s *GetAutoClusterEstimatedUtilityResponseBodyData) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *GetAutoClusterEstimatedUtilityResponseBodyData) SetBenefitJobCount(v int64) *GetAutoClusterEstimatedUtilityResponseBodyData {
	s.BenefitJobCount = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponseBodyData) SetCuUsage(v float64) *GetAutoClusterEstimatedUtilityResponseBodyData {
	s.CuUsage = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponseBodyData) SetDate(v string) *GetAutoClusterEstimatedUtilityResponseBodyData {
	s.Date = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponseBodyData) SetSavedCu(v float64) *GetAutoClusterEstimatedUtilityResponseBodyData {
	s.SavedCu = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponseBodyData) SetSavedShuffle(v float64) *GetAutoClusterEstimatedUtilityResponseBodyData {
	s.SavedShuffle = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponseBodyData) SetSavedTime(v float64) *GetAutoClusterEstimatedUtilityResponseBodyData {
	s.SavedTime = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityResponseBodyData) Validate() error {
	return dara.Validate(s)
}

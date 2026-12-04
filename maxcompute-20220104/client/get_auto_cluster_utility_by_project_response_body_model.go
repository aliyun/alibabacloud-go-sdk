// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterUtilityByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAutoClusterUtilityByProjectResponseBodyData) *GetAutoClusterUtilityByProjectResponseBody
	GetData() *GetAutoClusterUtilityByProjectResponseBodyData
	SetErrorCode(v string) *GetAutoClusterUtilityByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetAutoClusterUtilityByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetAutoClusterUtilityByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetAutoClusterUtilityByProjectResponseBody
	GetRequestId() *string
}

type GetAutoClusterUtilityByProjectResponseBody struct {
	// The result of querying the actual benefits of auto-clustering for the project.
	Data *GetAutoClusterUtilityByProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. You can provide this identifier to troubleshoot API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetAutoClusterUtilityByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterUtilityByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *GetAutoClusterUtilityByProjectResponseBody) GetData() *GetAutoClusterUtilityByProjectResponseBodyData {
	return s.Data
}

func (s *GetAutoClusterUtilityByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetAutoClusterUtilityByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetAutoClusterUtilityByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetAutoClusterUtilityByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAutoClusterUtilityByProjectResponseBody) SetData(v *GetAutoClusterUtilityByProjectResponseBodyData) *GetAutoClusterUtilityByProjectResponseBody {
	s.Data = v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponseBody) SetErrorCode(v string) *GetAutoClusterUtilityByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponseBody) SetErrorMsg(v string) *GetAutoClusterUtilityByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponseBody) SetHttpCode(v int32) *GetAutoClusterUtilityByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponseBody) SetRequestId(v string) *GetAutoClusterUtilityByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAutoClusterUtilityByProjectResponseBodyData struct {
	// The number of benefited jobs in the auto-clustering benefit statistics.
	//
	// example:
	//
	// 12
	BenefitJobCount *int64 `json:"benefitJobCount,omitempty" xml:"benefitJobCount,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 48.5
	CuUsage *float64 `json:"cuUsage,omitempty" xml:"cuUsage,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 20261014
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The amount of computing resources saved by auto-clustering, in CU hours.
	//
	// example:
	//
	// 12.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The amount of shuffle data saved by auto-clustering, in GB.
	//
	// example:
	//
	// 9.75
	SavedShuffle *float64 `json:"savedShuffle,omitempty" xml:"savedShuffle,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 15.5
	SavedTime *float64 `json:"savedTime,omitempty" xml:"savedTime,omitempty"`
}

func (s GetAutoClusterUtilityByProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterUtilityByProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAutoClusterUtilityByProjectResponseBodyData) GetBenefitJobCount() *int64 {
	return s.BenefitJobCount
}

func (s *GetAutoClusterUtilityByProjectResponseBodyData) GetCuUsage() *float64 {
	return s.CuUsage
}

func (s *GetAutoClusterUtilityByProjectResponseBodyData) GetDate() *string {
	return s.Date
}

func (s *GetAutoClusterUtilityByProjectResponseBodyData) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *GetAutoClusterUtilityByProjectResponseBodyData) GetSavedShuffle() *float64 {
	return s.SavedShuffle
}

func (s *GetAutoClusterUtilityByProjectResponseBodyData) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *GetAutoClusterUtilityByProjectResponseBodyData) SetBenefitJobCount(v int64) *GetAutoClusterUtilityByProjectResponseBodyData {
	s.BenefitJobCount = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponseBodyData) SetCuUsage(v float64) *GetAutoClusterUtilityByProjectResponseBodyData {
	s.CuUsage = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponseBodyData) SetDate(v string) *GetAutoClusterUtilityByProjectResponseBodyData {
	s.Date = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponseBodyData) SetSavedCu(v float64) *GetAutoClusterUtilityByProjectResponseBodyData {
	s.SavedCu = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponseBodyData) SetSavedShuffle(v float64) *GetAutoClusterUtilityByProjectResponseBodyData {
	s.SavedShuffle = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponseBodyData) SetSavedTime(v float64) *GetAutoClusterUtilityByProjectResponseBodyData {
	s.SavedTime = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponseBodyData) Validate() error {
	return dara.Validate(s)
}

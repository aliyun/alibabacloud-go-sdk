// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterUtilityResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAutoClusterUtilityResponseBodyData) *GetAutoClusterUtilityResponseBody
	GetData() *GetAutoClusterUtilityResponseBodyData
	SetErrorCode(v string) *GetAutoClusterUtilityResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetAutoClusterUtilityResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetAutoClusterUtilityResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetAutoClusterUtilityResponseBody
	GetRequestId() *string
}

type GetAutoClusterUtilityResponseBody struct {
	// The results of querying the actual benefits of automatic clustering for the tenant.
	Data *GetAutoClusterUtilityResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. Provide this identifier when you troubleshoot API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetAutoClusterUtilityResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterUtilityResponseBody) GoString() string {
	return s.String()
}

func (s *GetAutoClusterUtilityResponseBody) GetData() *GetAutoClusterUtilityResponseBodyData {
	return s.Data
}

func (s *GetAutoClusterUtilityResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetAutoClusterUtilityResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetAutoClusterUtilityResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetAutoClusterUtilityResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAutoClusterUtilityResponseBody) SetData(v *GetAutoClusterUtilityResponseBodyData) *GetAutoClusterUtilityResponseBody {
	s.Data = v
	return s
}

func (s *GetAutoClusterUtilityResponseBody) SetErrorCode(v string) *GetAutoClusterUtilityResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetAutoClusterUtilityResponseBody) SetErrorMsg(v string) *GetAutoClusterUtilityResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetAutoClusterUtilityResponseBody) SetHttpCode(v int32) *GetAutoClusterUtilityResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetAutoClusterUtilityResponseBody) SetRequestId(v string) *GetAutoClusterUtilityResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAutoClusterUtilityResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAutoClusterUtilityResponseBodyData struct {
	// The number of jobs that benefited from automatic clustering.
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
	// The amount of computing resources saved by automatic clustering, in compute unit (CU) hours.
	//
	// example:
	//
	// 12.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The volume of shuffle data saved by automatic clustering, in GB.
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

func (s GetAutoClusterUtilityResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterUtilityResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAutoClusterUtilityResponseBodyData) GetBenefitJobCount() *int64 {
	return s.BenefitJobCount
}

func (s *GetAutoClusterUtilityResponseBodyData) GetCuUsage() *float64 {
	return s.CuUsage
}

func (s *GetAutoClusterUtilityResponseBodyData) GetDate() *string {
	return s.Date
}

func (s *GetAutoClusterUtilityResponseBodyData) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *GetAutoClusterUtilityResponseBodyData) GetSavedShuffle() *float64 {
	return s.SavedShuffle
}

func (s *GetAutoClusterUtilityResponseBodyData) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *GetAutoClusterUtilityResponseBodyData) SetBenefitJobCount(v int64) *GetAutoClusterUtilityResponseBodyData {
	s.BenefitJobCount = &v
	return s
}

func (s *GetAutoClusterUtilityResponseBodyData) SetCuUsage(v float64) *GetAutoClusterUtilityResponseBodyData {
	s.CuUsage = &v
	return s
}

func (s *GetAutoClusterUtilityResponseBodyData) SetDate(v string) *GetAutoClusterUtilityResponseBodyData {
	s.Date = &v
	return s
}

func (s *GetAutoClusterUtilityResponseBodyData) SetSavedCu(v float64) *GetAutoClusterUtilityResponseBodyData {
	s.SavedCu = &v
	return s
}

func (s *GetAutoClusterUtilityResponseBodyData) SetSavedShuffle(v float64) *GetAutoClusterUtilityResponseBodyData {
	s.SavedShuffle = &v
	return s
}

func (s *GetAutoClusterUtilityResponseBodyData) SetSavedTime(v float64) *GetAutoClusterUtilityResponseBodyData {
	s.SavedTime = &v
	return s
}

func (s *GetAutoClusterUtilityResponseBodyData) Validate() error {
	return dara.Validate(s)
}

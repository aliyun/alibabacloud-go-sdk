// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTopJobInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListTopJobInfoResponseBodyData) *ListTopJobInfoResponseBody
	GetData() *ListTopJobInfoResponseBodyData
	SetErrorCode(v string) *ListTopJobInfoResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListTopJobInfoResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListTopJobInfoResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListTopJobInfoResponseBody
	GetRequestId() *string
}

type ListTopJobInfoResponseBody struct {
	Data      *ListTopJobInfoResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	ErrorCode *string                         `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                         `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	HttpCode  *int32                          `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	RequestId *string                         `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListTopJobInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTopJobInfoResponseBody) GoString() string {
	return s.String()
}

func (s *ListTopJobInfoResponseBody) GetData() *ListTopJobInfoResponseBodyData {
	return s.Data
}

func (s *ListTopJobInfoResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListTopJobInfoResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListTopJobInfoResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListTopJobInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTopJobInfoResponseBody) SetData(v *ListTopJobInfoResponseBodyData) *ListTopJobInfoResponseBody {
	s.Data = v
	return s
}

func (s *ListTopJobInfoResponseBody) SetErrorCode(v string) *ListTopJobInfoResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListTopJobInfoResponseBody) SetErrorMsg(v string) *ListTopJobInfoResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListTopJobInfoResponseBody) SetHttpCode(v int32) *ListTopJobInfoResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListTopJobInfoResponseBody) SetRequestId(v string) *ListTopJobInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTopJobInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTopJobInfoResponseBodyData struct {
	JobInfoType    *string                                         `json:"jobInfoType,omitempty" xml:"jobInfoType,omitempty"`
	Metric         *string                                         `json:"metric,omitempty" xml:"metric,omitempty"`
	TopJobInfoList []*ListTopJobInfoResponseBodyDataTopJobInfoList `json:"topJobInfoList,omitempty" xml:"topJobInfoList,omitempty" type:"Repeated"`
	Type           *string                                         `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListTopJobInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListTopJobInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListTopJobInfoResponseBodyData) GetJobInfoType() *string {
	return s.JobInfoType
}

func (s *ListTopJobInfoResponseBodyData) GetMetric() *string {
	return s.Metric
}

func (s *ListTopJobInfoResponseBodyData) GetTopJobInfoList() []*ListTopJobInfoResponseBodyDataTopJobInfoList {
	return s.TopJobInfoList
}

func (s *ListTopJobInfoResponseBodyData) GetType() *string {
	return s.Type
}

func (s *ListTopJobInfoResponseBodyData) SetJobInfoType(v string) *ListTopJobInfoResponseBodyData {
	s.JobInfoType = &v
	return s
}

func (s *ListTopJobInfoResponseBodyData) SetMetric(v string) *ListTopJobInfoResponseBodyData {
	s.Metric = &v
	return s
}

func (s *ListTopJobInfoResponseBodyData) SetTopJobInfoList(v []*ListTopJobInfoResponseBodyDataTopJobInfoList) *ListTopJobInfoResponseBodyData {
	s.TopJobInfoList = v
	return s
}

func (s *ListTopJobInfoResponseBodyData) SetType(v string) *ListTopJobInfoResponseBodyData {
	s.Type = &v
	return s
}

func (s *ListTopJobInfoResponseBodyData) Validate() error {
	if s.TopJobInfoList != nil {
		for _, item := range s.TopJobInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTopJobInfoResponseBodyDataTopJobInfoList struct {
	Id       *string             `json:"id,omitempty" xml:"id,omitempty"`
	Status   *string             `json:"status,omitempty" xml:"status,omitempty"`
	ValueMap map[string]*float64 `json:"valueMap,omitempty" xml:"valueMap,omitempty"`
}

func (s ListTopJobInfoResponseBodyDataTopJobInfoList) String() string {
	return dara.Prettify(s)
}

func (s ListTopJobInfoResponseBodyDataTopJobInfoList) GoString() string {
	return s.String()
}

func (s *ListTopJobInfoResponseBodyDataTopJobInfoList) GetId() *string {
	return s.Id
}

func (s *ListTopJobInfoResponseBodyDataTopJobInfoList) GetStatus() *string {
	return s.Status
}

func (s *ListTopJobInfoResponseBodyDataTopJobInfoList) GetValueMap() map[string]*float64 {
	return s.ValueMap
}

func (s *ListTopJobInfoResponseBodyDataTopJobInfoList) SetId(v string) *ListTopJobInfoResponseBodyDataTopJobInfoList {
	s.Id = &v
	return s
}

func (s *ListTopJobInfoResponseBodyDataTopJobInfoList) SetStatus(v string) *ListTopJobInfoResponseBodyDataTopJobInfoList {
	s.Status = &v
	return s
}

func (s *ListTopJobInfoResponseBodyDataTopJobInfoList) SetValueMap(v map[string]*float64) *ListTopJobInfoResponseBodyDataTopJobInfoList {
	s.ValueMap = v
	return s
}

func (s *ListTopJobInfoResponseBodyDataTopJobInfoList) Validate() error {
	return dara.Validate(s)
}

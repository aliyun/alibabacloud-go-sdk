// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPeriodicTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListPeriodicTasksResponseBodyData) *ListPeriodicTasksResponseBody
	GetData() *ListPeriodicTasksResponseBodyData
	SetErrorCode(v string) *ListPeriodicTasksResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListPeriodicTasksResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListPeriodicTasksResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListPeriodicTasksResponseBody
	GetRequestId() *string
}

type ListPeriodicTasksResponseBody struct {
	Data      *ListPeriodicTasksResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	ErrorCode *string                            `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                            `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	HttpCode  *int32                             `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	RequestId *string                            `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListPeriodicTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListPeriodicTasksResponseBody) GoString() string {
	return s.String()
}

func (s *ListPeriodicTasksResponseBody) GetData() *ListPeriodicTasksResponseBodyData {
	return s.Data
}

func (s *ListPeriodicTasksResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListPeriodicTasksResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListPeriodicTasksResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListPeriodicTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListPeriodicTasksResponseBody) SetData(v *ListPeriodicTasksResponseBodyData) *ListPeriodicTasksResponseBody {
	s.Data = v
	return s
}

func (s *ListPeriodicTasksResponseBody) SetErrorCode(v string) *ListPeriodicTasksResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListPeriodicTasksResponseBody) SetErrorMsg(v string) *ListPeriodicTasksResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListPeriodicTasksResponseBody) SetHttpCode(v int32) *ListPeriodicTasksResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListPeriodicTasksResponseBody) SetRequestId(v string) *ListPeriodicTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListPeriodicTasksResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListPeriodicTasksResponseBodyData struct {
	DataList []*ListPeriodicTasksResponseBodyDataDataList `json:"dataList,omitempty" xml:"dataList,omitempty" type:"Repeated"`
	Marker   *string                                      `json:"marker,omitempty" xml:"marker,omitempty"`
	MaxItem  *int32                                       `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
}

func (s ListPeriodicTasksResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListPeriodicTasksResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListPeriodicTasksResponseBodyData) GetDataList() []*ListPeriodicTasksResponseBodyDataDataList {
	return s.DataList
}

func (s *ListPeriodicTasksResponseBodyData) GetMarker() *string {
	return s.Marker
}

func (s *ListPeriodicTasksResponseBodyData) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListPeriodicTasksResponseBodyData) SetDataList(v []*ListPeriodicTasksResponseBodyDataDataList) *ListPeriodicTasksResponseBodyData {
	s.DataList = v
	return s
}

func (s *ListPeriodicTasksResponseBodyData) SetMarker(v string) *ListPeriodicTasksResponseBodyData {
	s.Marker = &v
	return s
}

func (s *ListPeriodicTasksResponseBodyData) SetMaxItem(v int32) *ListPeriodicTasksResponseBodyData {
	s.MaxItem = &v
	return s
}

func (s *ListPeriodicTasksResponseBodyData) Validate() error {
	if s.DataList != nil {
		for _, item := range s.DataList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPeriodicTasksResponseBodyDataDataList struct {
	CreatedTime      *int64  `json:"createdTime,omitempty" xml:"createdTime,omitempty"`
	Id               *string `json:"id,omitempty" xml:"id,omitempty"`
	LastModifiedTime *int64  `json:"lastModifiedTime,omitempty" xml:"lastModifiedTime,omitempty"`
	Name             *string `json:"name,omitempty" xml:"name,omitempty"`
	Owner            *string `json:"owner,omitempty" xml:"owner,omitempty"`
	Status           *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListPeriodicTasksResponseBodyDataDataList) String() string {
	return dara.Prettify(s)
}

func (s ListPeriodicTasksResponseBodyDataDataList) GoString() string {
	return s.String()
}

func (s *ListPeriodicTasksResponseBodyDataDataList) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *ListPeriodicTasksResponseBodyDataDataList) GetId() *string {
	return s.Id
}

func (s *ListPeriodicTasksResponseBodyDataDataList) GetLastModifiedTime() *int64 {
	return s.LastModifiedTime
}

func (s *ListPeriodicTasksResponseBodyDataDataList) GetName() *string {
	return s.Name
}

func (s *ListPeriodicTasksResponseBodyDataDataList) GetOwner() *string {
	return s.Owner
}

func (s *ListPeriodicTasksResponseBodyDataDataList) GetStatus() *string {
	return s.Status
}

func (s *ListPeriodicTasksResponseBodyDataDataList) SetCreatedTime(v int64) *ListPeriodicTasksResponseBodyDataDataList {
	s.CreatedTime = &v
	return s
}

func (s *ListPeriodicTasksResponseBodyDataDataList) SetId(v string) *ListPeriodicTasksResponseBodyDataDataList {
	s.Id = &v
	return s
}

func (s *ListPeriodicTasksResponseBodyDataDataList) SetLastModifiedTime(v int64) *ListPeriodicTasksResponseBodyDataDataList {
	s.LastModifiedTime = &v
	return s
}

func (s *ListPeriodicTasksResponseBodyDataDataList) SetName(v string) *ListPeriodicTasksResponseBodyDataDataList {
	s.Name = &v
	return s
}

func (s *ListPeriodicTasksResponseBodyDataDataList) SetOwner(v string) *ListPeriodicTasksResponseBodyDataDataList {
	s.Owner = &v
	return s
}

func (s *ListPeriodicTasksResponseBodyDataDataList) SetStatus(v string) *ListPeriodicTasksResponseBodyDataDataList {
	s.Status = &v
	return s
}

func (s *ListPeriodicTasksResponseBodyDataDataList) Validate() error {
	return dara.Validate(s)
}

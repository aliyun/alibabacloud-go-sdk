// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoMvProjectsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAutoMvProjectsResponseBodyData) *ListAutoMvProjectsResponseBody
	GetData() *ListAutoMvProjectsResponseBodyData
	SetErrorCode(v string) *ListAutoMvProjectsResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListAutoMvProjectsResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListAutoMvProjectsResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListAutoMvProjectsResponseBody
	GetRequestId() *string
}

type ListAutoMvProjectsResponseBody struct {
	// The list of project configurations and the cursor pagination information.
	Data *ListAutoMvProjectsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. Provide this identifier when you troubleshoot call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListAutoMvProjectsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvProjectsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAutoMvProjectsResponseBody) GetData() *ListAutoMvProjectsResponseBodyData {
	return s.Data
}

func (s *ListAutoMvProjectsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAutoMvProjectsResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListAutoMvProjectsResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListAutoMvProjectsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAutoMvProjectsResponseBody) SetData(v *ListAutoMvProjectsResponseBodyData) *ListAutoMvProjectsResponseBody {
	s.Data = v
	return s
}

func (s *ListAutoMvProjectsResponseBody) SetErrorCode(v string) *ListAutoMvProjectsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAutoMvProjectsResponseBody) SetErrorMsg(v string) *ListAutoMvProjectsResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListAutoMvProjectsResponseBody) SetHttpCode(v int32) *ListAutoMvProjectsResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListAutoMvProjectsResponseBody) SetRequestId(v string) *ListAutoMvProjectsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAutoMvProjectsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAutoMvProjectsResponseBodyData struct {
	// The list of automatic materialized view configurations for the projects.
	DataList []*ListAutoMvProjectsResponseBodyDataDataList `json:"dataList,omitempty" xml:"dataList,omitempty" type:"Repeated"`
	// The pagination cursor for the next page.
	//
	// example:
	//
	// example_next_marker
	Marker *string `json:"marker,omitempty" xml:"marker,omitempty"`
	// The maximum number of records returned on the current page.
	//
	// example:
	//
	// 10
	MaxItem *int32 `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
}

func (s ListAutoMvProjectsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvProjectsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAutoMvProjectsResponseBodyData) GetDataList() []*ListAutoMvProjectsResponseBodyDataDataList {
	return s.DataList
}

func (s *ListAutoMvProjectsResponseBodyData) GetMarker() *string {
	return s.Marker
}

func (s *ListAutoMvProjectsResponseBodyData) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListAutoMvProjectsResponseBodyData) SetDataList(v []*ListAutoMvProjectsResponseBodyDataDataList) *ListAutoMvProjectsResponseBodyData {
	s.DataList = v
	return s
}

func (s *ListAutoMvProjectsResponseBodyData) SetMarker(v string) *ListAutoMvProjectsResponseBodyData {
	s.Marker = &v
	return s
}

func (s *ListAutoMvProjectsResponseBodyData) SetMaxItem(v int32) *ListAutoMvProjectsResponseBodyData {
	s.MaxItem = &v
	return s
}

func (s *ListAutoMvProjectsResponseBodyData) Validate() error {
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

type ListAutoMvProjectsResponseBodyDataDataList struct {
	// Indicates whether automatic materialized views are enabled.
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The name of the MaxCompute project.
	//
	// example:
	//
	// example_project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The storage quota for automatic materialized views, in GB. A value of -1 indicates that no quota is configured.
	//
	// example:
	//
	// 100
	StorageSize *int64 `json:"storageSize,omitempty" xml:"storageSize,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This operation does not populate this field.
	SystemGrayscale *bool `json:"systemGrayscale,omitempty" xml:"systemGrayscale,omitempty"`
}

func (s ListAutoMvProjectsResponseBodyDataDataList) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvProjectsResponseBodyDataDataList) GoString() string {
	return s.String()
}

func (s *ListAutoMvProjectsResponseBodyDataDataList) GetEnable() *bool {
	return s.Enable
}

func (s *ListAutoMvProjectsResponseBodyDataDataList) GetProject() *string {
	return s.Project
}

func (s *ListAutoMvProjectsResponseBodyDataDataList) GetStorageSize() *int64 {
	return s.StorageSize
}

func (s *ListAutoMvProjectsResponseBodyDataDataList) GetSystemGrayscale() *bool {
	return s.SystemGrayscale
}

func (s *ListAutoMvProjectsResponseBodyDataDataList) SetEnable(v bool) *ListAutoMvProjectsResponseBodyDataDataList {
	s.Enable = &v
	return s
}

func (s *ListAutoMvProjectsResponseBodyDataDataList) SetProject(v string) *ListAutoMvProjectsResponseBodyDataDataList {
	s.Project = &v
	return s
}

func (s *ListAutoMvProjectsResponseBodyDataDataList) SetStorageSize(v int64) *ListAutoMvProjectsResponseBodyDataDataList {
	s.StorageSize = &v
	return s
}

func (s *ListAutoMvProjectsResponseBodyDataDataList) SetSystemGrayscale(v bool) *ListAutoMvProjectsResponseBodyDataDataList {
	s.SystemGrayscale = &v
	return s
}

func (s *ListAutoMvProjectsResponseBodyDataDataList) Validate() error {
	return dara.Validate(s)
}

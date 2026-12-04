// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListImagesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListImagesResponseBodyData) *ListImagesResponseBody
	GetData() *ListImagesResponseBodyData
	SetErrorCode(v string) *ListImagesResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListImagesResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListImagesResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListImagesResponseBody
	GetRequestId() *string
}

type ListImagesResponseBody struct {
	// The list of images and cursor pagination information.
	Data *ListImagesResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier for the API request. Provide this identifier when troubleshooting issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListImagesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListImagesResponseBody) GoString() string {
	return s.String()
}

func (s *ListImagesResponseBody) GetData() *ListImagesResponseBodyData {
	return s.Data
}

func (s *ListImagesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListImagesResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListImagesResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListImagesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListImagesResponseBody) SetData(v *ListImagesResponseBodyData) *ListImagesResponseBody {
	s.Data = v
	return s
}

func (s *ListImagesResponseBody) SetErrorCode(v string) *ListImagesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListImagesResponseBody) SetErrorMsg(v string) *ListImagesResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListImagesResponseBody) SetHttpCode(v int32) *ListImagesResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListImagesResponseBody) SetRequestId(v string) *ListImagesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListImagesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListImagesResponseBodyData struct {
	// The list of images that meet the query conditions.
	DataList []*ListImagesResponseBodyDataDataList `json:"dataList,omitempty" xml:"dataList,omitempty" type:"Repeated"`
	// The pagination cursor for the next page.
	//
	// example:
	//
	// example_next_marker
	Marker *string `json:"marker,omitempty" xml:"marker,omitempty"`
	// The maximum number of entries to return in this query.
	//
	// example:
	//
	// 10
	MaxItem *int32 `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
}

func (s ListImagesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListImagesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListImagesResponseBodyData) GetDataList() []*ListImagesResponseBodyDataDataList {
	return s.DataList
}

func (s *ListImagesResponseBodyData) GetMarker() *string {
	return s.Marker
}

func (s *ListImagesResponseBodyData) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListImagesResponseBodyData) SetDataList(v []*ListImagesResponseBodyDataDataList) *ListImagesResponseBodyData {
	s.DataList = v
	return s
}

func (s *ListImagesResponseBodyData) SetMarker(v string) *ListImagesResponseBodyData {
	s.Marker = &v
	return s
}

func (s *ListImagesResponseBodyData) SetMaxItem(v int32) *ListImagesResponseBodyData {
	s.MaxItem = &v
	return s
}

func (s *ListImagesResponseBodyData) Validate() error {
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

type ListImagesResponseBodyDataDataList struct {
	// The image description.
	//
	// example:
	//
	// Python data processing environment
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// The creation time of the custom image. The value is a UNIX timestamp in seconds. This field is omitted for built-in images.
	//
	// example:
	//
	// 1795132800
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The label of the built-in image. This field is omitted for custom images.
	//
	// example:
	//
	// Python
	Label *string `json:"label,omitempty" xml:"label,omitempty"`
	// The name of the image.
	//
	// example:
	//
	// example_python_image
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The source address of the custom image in Container Registry. The address includes the namespace, repository, and version tag.
	//
	// example:
	//
	// registry.cn-hangzhou.aliyuncs.com/example_namespace/example_python:1.0
	Repository *string `json:"repository,omitempty" xml:"repository,omitempty"`
	// The size of the custom image. The value is a string that contains the numeric value and unit. This field is omitted for built-in images.
	//
	// example:
	//
	// 256MB
	Size *string `json:"size,omitempty" xml:"size,omitempty"`
	// The status of the custom image. Valid values: INITIALIZING (initializing), SUCCESS (normal), FAILED (failed), and DELETING (deleting). This field is omitted for built-in images.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The version of the built-in image. For custom images, you can view the tag from the image source address.
	//
	// example:
	//
	// 3.11
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s ListImagesResponseBodyDataDataList) String() string {
	return dara.Prettify(s)
}

func (s ListImagesResponseBodyDataDataList) GoString() string {
	return s.String()
}

func (s *ListImagesResponseBodyDataDataList) GetComment() *string {
	return s.Comment
}

func (s *ListImagesResponseBodyDataDataList) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListImagesResponseBodyDataDataList) GetLabel() *string {
	return s.Label
}

func (s *ListImagesResponseBodyDataDataList) GetName() *string {
	return s.Name
}

func (s *ListImagesResponseBodyDataDataList) GetRepository() *string {
	return s.Repository
}

func (s *ListImagesResponseBodyDataDataList) GetSize() *string {
	return s.Size
}

func (s *ListImagesResponseBodyDataDataList) GetStatus() *string {
	return s.Status
}

func (s *ListImagesResponseBodyDataDataList) GetVersion() *string {
	return s.Version
}

func (s *ListImagesResponseBodyDataDataList) SetComment(v string) *ListImagesResponseBodyDataDataList {
	s.Comment = &v
	return s
}

func (s *ListImagesResponseBodyDataDataList) SetCreateTime(v int64) *ListImagesResponseBodyDataDataList {
	s.CreateTime = &v
	return s
}

func (s *ListImagesResponseBodyDataDataList) SetLabel(v string) *ListImagesResponseBodyDataDataList {
	s.Label = &v
	return s
}

func (s *ListImagesResponseBodyDataDataList) SetName(v string) *ListImagesResponseBodyDataDataList {
	s.Name = &v
	return s
}

func (s *ListImagesResponseBodyDataDataList) SetRepository(v string) *ListImagesResponseBodyDataDataList {
	s.Repository = &v
	return s
}

func (s *ListImagesResponseBodyDataDataList) SetSize(v string) *ListImagesResponseBodyDataDataList {
	s.Size = &v
	return s
}

func (s *ListImagesResponseBodyDataDataList) SetStatus(v string) *ListImagesResponseBodyDataDataList {
	s.Status = &v
	return s
}

func (s *ListImagesResponseBodyDataDataList) SetVersion(v string) *ListImagesResponseBodyDataDataList {
	s.Version = &v
	return s
}

func (s *ListImagesResponseBodyDataDataList) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetImageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetImageResponseBodyData) *GetImageResponseBody
	GetData() *GetImageResponseBodyData
	SetErrorCode(v string) *GetImageResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetImageResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetImageResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetImageResponseBody
	GetRequestId() *string
}

type GetImageResponseBody struct {
	// The image details.
	Data *GetImageResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetImageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetImageResponseBody) GoString() string {
	return s.String()
}

func (s *GetImageResponseBody) GetData() *GetImageResponseBodyData {
	return s.Data
}

func (s *GetImageResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetImageResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetImageResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetImageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetImageResponseBody) SetData(v *GetImageResponseBodyData) *GetImageResponseBody {
	s.Data = v
	return s
}

func (s *GetImageResponseBody) SetErrorCode(v string) *GetImageResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetImageResponseBody) SetErrorMsg(v string) *GetImageResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetImageResponseBody) SetHttpCode(v int32) *GetImageResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetImageResponseBody) SetRequestId(v string) *GetImageResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetImageResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetImageResponseBodyData struct {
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
	// The size of the custom image. The value is a string that includes the numeric value and unit. This field is omitted for built-in images.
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
	// The version of the built-in image. For a custom image, you can view the tag in the image source address.
	//
	// example:
	//
	// 3.11
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s GetImageResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetImageResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetImageResponseBodyData) GetComment() *string {
	return s.Comment
}

func (s *GetImageResponseBodyData) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetImageResponseBodyData) GetLabel() *string {
	return s.Label
}

func (s *GetImageResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetImageResponseBodyData) GetRepository() *string {
	return s.Repository
}

func (s *GetImageResponseBodyData) GetSize() *string {
	return s.Size
}

func (s *GetImageResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetImageResponseBodyData) GetVersion() *string {
	return s.Version
}

func (s *GetImageResponseBodyData) SetComment(v string) *GetImageResponseBodyData {
	s.Comment = &v
	return s
}

func (s *GetImageResponseBodyData) SetCreateTime(v int64) *GetImageResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *GetImageResponseBodyData) SetLabel(v string) *GetImageResponseBodyData {
	s.Label = &v
	return s
}

func (s *GetImageResponseBodyData) SetName(v string) *GetImageResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetImageResponseBodyData) SetRepository(v string) *GetImageResponseBodyData {
	s.Repository = &v
	return s
}

func (s *GetImageResponseBodyData) SetSize(v string) *GetImageResponseBodyData {
	s.Size = &v
	return s
}

func (s *GetImageResponseBodyData) SetStatus(v string) *GetImageResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetImageResponseBodyData) SetVersion(v string) *GetImageResponseBodyData {
	s.Version = &v
	return s
}

func (s *GetImageResponseBodyData) Validate() error {
	return dara.Validate(s)
}

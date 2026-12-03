// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUploadedArtifactsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListUploadedArtifactsResponseBodyData) *ListUploadedArtifactsResponseBody
	GetData() []*ListUploadedArtifactsResponseBodyData
	SetErrorCode(v string) *ListUploadedArtifactsResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *ListUploadedArtifactsResponseBody
	GetErrorMessage() *string
	SetHttpCode(v int32) *ListUploadedArtifactsResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListUploadedArtifactsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListUploadedArtifactsResponseBody
	GetSuccess() *bool
}

type ListUploadedArtifactsResponseBody struct {
	// The list of uploaded artifacts.
	Data []*ListUploadedArtifactsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The error code. This parameter is not empty when the success parameter is false, and is empty when the success parameter is true.
	//
	// example:
	//
	// 990301
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This parameter is not empty when the success parameter is false, and is empty when the success parameter is true.
	//
	// example:
	//
	// The file does not exist
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The business status code, which is always 200. The success parameter indicates whether the request is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1234567890
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ListUploadedArtifactsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListUploadedArtifactsResponseBody) GoString() string {
	return s.String()
}

func (s *ListUploadedArtifactsResponseBody) GetData() []*ListUploadedArtifactsResponseBodyData {
	return s.Data
}

func (s *ListUploadedArtifactsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListUploadedArtifactsResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListUploadedArtifactsResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListUploadedArtifactsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListUploadedArtifactsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListUploadedArtifactsResponseBody) SetData(v []*ListUploadedArtifactsResponseBodyData) *ListUploadedArtifactsResponseBody {
	s.Data = v
	return s
}

func (s *ListUploadedArtifactsResponseBody) SetErrorCode(v string) *ListUploadedArtifactsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListUploadedArtifactsResponseBody) SetErrorMessage(v string) *ListUploadedArtifactsResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *ListUploadedArtifactsResponseBody) SetHttpCode(v int32) *ListUploadedArtifactsResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListUploadedArtifactsResponseBody) SetRequestId(v string) *ListUploadedArtifactsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListUploadedArtifactsResponseBody) SetSuccess(v bool) *ListUploadedArtifactsResponseBody {
	s.Success = &v
	return s
}

func (s *ListUploadedArtifactsResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListUploadedArtifactsResponseBodyData struct {
	// The creation time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1631608800000
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The file name.
	//
	// example:
	//
	// my-artifact.jar
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The remark.
	//
	// example:
	//
	// Custom JAR package for real-time statistics jobs
	Remark *string `json:"remark,omitempty" xml:"remark,omitempty"`
	// The URI of the artifact in the storage system.
	//
	// example:
	//
	// oss://flink-fullymanaged-ws-123/artifacts/namespaces/test-default/2026-11-30T02-00-00Z/my-artifact.jar
	Uri *string `json:"uri,omitempty" xml:"uri,omitempty"`
}

func (s ListUploadedArtifactsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListUploadedArtifactsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListUploadedArtifactsResponseBodyData) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListUploadedArtifactsResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *ListUploadedArtifactsResponseBodyData) GetRemark() *string {
	return s.Remark
}

func (s *ListUploadedArtifactsResponseBodyData) GetUri() *string {
	return s.Uri
}

func (s *ListUploadedArtifactsResponseBodyData) SetCreateTime(v int64) *ListUploadedArtifactsResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *ListUploadedArtifactsResponseBodyData) SetFileName(v string) *ListUploadedArtifactsResponseBodyData {
	s.FileName = &v
	return s
}

func (s *ListUploadedArtifactsResponseBodyData) SetRemark(v string) *ListUploadedArtifactsResponseBodyData {
	s.Remark = &v
	return s
}

func (s *ListUploadedArtifactsResponseBodyData) SetUri(v string) *ListUploadedArtifactsResponseBodyData {
	s.Uri = &v
	return s
}

func (s *ListUploadedArtifactsResponseBodyData) Validate() error {
	return dara.Validate(s)
}

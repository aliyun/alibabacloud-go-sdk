// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetResourceInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetResourceInfoResponseBodyData) *GetResourceInfoResponseBody
	GetData() *GetResourceInfoResponseBodyData
	SetErrorCode(v string) *GetResourceInfoResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetResourceInfoResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetResourceInfoResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetResourceInfoResponseBody
	GetRequestId() *string
}

type GetResourceInfoResponseBody struct {
	// The metadata of the resource.
	Data *GetResourceInfoResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the call fails.
	//
	// example:
	//
	// ILLEGAL_ARGUMENT
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// projectName cannot be empty
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code returned for an error response. The example indicates a parameter validation failure.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The ID of the request. You can use the request ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetResourceInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetResourceInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetResourceInfoResponseBody) GetData() *GetResourceInfoResponseBodyData {
	return s.Data
}

func (s *GetResourceInfoResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetResourceInfoResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetResourceInfoResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetResourceInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetResourceInfoResponseBody) SetData(v *GetResourceInfoResponseBodyData) *GetResourceInfoResponseBody {
	s.Data = v
	return s
}

func (s *GetResourceInfoResponseBody) SetErrorCode(v string) *GetResourceInfoResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetResourceInfoResponseBody) SetErrorMsg(v string) *GetResourceInfoResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetResourceInfoResponseBody) SetHttpCode(v int32) *GetResourceInfoResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetResourceInfoResponseBody) SetRequestId(v string) *GetResourceInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetResourceInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetResourceInfoResponseBodyData struct {
	// The comment of the resource.
	//
	// example:
	//
	// Sample function dependency
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// The MD5 digest of the file resource content.
	//
	// example:
	//
	// d41d8cd98f00b204e9800998ecf8427e
	ContentMD5 *string `json:"contentMD5,omitempty" xml:"contentMD5,omitempty"`
	// The time when the resource was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1793520000000
	CreationTime *int64 `json:"creationTime,omitempty" xml:"creationTime,omitempty"`
	// The display name, which consists of the project name, schema name, and resource name.
	//
	// example:
	//
	// EXAMPLE_PROJECT.EXAMPLE_SCHEMA.example.jar
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The time when the resource was last modified. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1793520000000
	LastModifiedTime *int64 `json:"lastModifiedTime,omitempty" xml:"lastModifiedTime,omitempty"`
	// The account identifier of the user who last updated the resource.
	//
	// example:
	//
	// 1234567890123456
	LastUpdator *string `json:"lastUpdator,omitempty" xml:"lastUpdator,omitempty"`
	// The name of the resource.
	//
	// example:
	//
	// example.jar
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The account identifier of the object owner.
	//
	// example:
	//
	// 1234567890123456
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// The name of the schema.
	//
	// example:
	//
	// example_schema
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
	// The size of the resource, in bytes.
	//
	// example:
	//
	// 1024
	Size *int64 `json:"size,omitempty" xml:"size,omitempty"`
	// The resource type. The example indicates a JAR resource.
	//
	// example:
	//
	// JAR
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetResourceInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetResourceInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetResourceInfoResponseBodyData) GetComment() *string {
	return s.Comment
}

func (s *GetResourceInfoResponseBodyData) GetContentMD5() *string {
	return s.ContentMD5
}

func (s *GetResourceInfoResponseBodyData) GetCreationTime() *int64 {
	return s.CreationTime
}

func (s *GetResourceInfoResponseBodyData) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetResourceInfoResponseBodyData) GetLastModifiedTime() *int64 {
	return s.LastModifiedTime
}

func (s *GetResourceInfoResponseBodyData) GetLastUpdator() *string {
	return s.LastUpdator
}

func (s *GetResourceInfoResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetResourceInfoResponseBodyData) GetOwner() *string {
	return s.Owner
}

func (s *GetResourceInfoResponseBodyData) GetSchema() *string {
	return s.Schema
}

func (s *GetResourceInfoResponseBodyData) GetSize() *int64 {
	return s.Size
}

func (s *GetResourceInfoResponseBodyData) GetType() *string {
	return s.Type
}

func (s *GetResourceInfoResponseBodyData) SetComment(v string) *GetResourceInfoResponseBodyData {
	s.Comment = &v
	return s
}

func (s *GetResourceInfoResponseBodyData) SetContentMD5(v string) *GetResourceInfoResponseBodyData {
	s.ContentMD5 = &v
	return s
}

func (s *GetResourceInfoResponseBodyData) SetCreationTime(v int64) *GetResourceInfoResponseBodyData {
	s.CreationTime = &v
	return s
}

func (s *GetResourceInfoResponseBodyData) SetDisplayName(v string) *GetResourceInfoResponseBodyData {
	s.DisplayName = &v
	return s
}

func (s *GetResourceInfoResponseBodyData) SetLastModifiedTime(v int64) *GetResourceInfoResponseBodyData {
	s.LastModifiedTime = &v
	return s
}

func (s *GetResourceInfoResponseBodyData) SetLastUpdator(v string) *GetResourceInfoResponseBodyData {
	s.LastUpdator = &v
	return s
}

func (s *GetResourceInfoResponseBodyData) SetName(v string) *GetResourceInfoResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetResourceInfoResponseBodyData) SetOwner(v string) *GetResourceInfoResponseBodyData {
	s.Owner = &v
	return s
}

func (s *GetResourceInfoResponseBodyData) SetSchema(v string) *GetResourceInfoResponseBodyData {
	s.Schema = &v
	return s
}

func (s *GetResourceInfoResponseBodyData) SetSize(v int64) *GetResourceInfoResponseBodyData {
	s.Size = &v
	return s
}

func (s *GetResourceInfoResponseBodyData) SetType(v string) *GetResourceInfoResponseBodyData {
	s.Type = &v
	return s
}

func (s *GetResourceInfoResponseBodyData) Validate() error {
	return dara.Validate(s)
}

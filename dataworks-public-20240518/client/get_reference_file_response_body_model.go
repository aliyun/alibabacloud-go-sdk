// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetReferenceFileResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetReferenceFileResponseBody
	GetCode() *string
	SetData(v *GetReferenceFileResponseBodyData) *GetReferenceFileResponseBody
	GetData() *GetReferenceFileResponseBodyData
	SetMessage(v string) *GetReferenceFileResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetReferenceFileResponseBody
	GetRequestId() *string
}

type GetReferenceFileResponseBody struct {
	// The BFF response code. The string `200` indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The metadata of the reference file.
	//
	// example:
	//
	// {"FileName":"knowledge.md","UploadingStatus":"Uploaded"}
	Data *GetReferenceFileResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The BFF request result description. This parameter may be empty if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0000-ABCD-1234
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetReferenceFileResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetReferenceFileResponseBody) GoString() string {
	return s.String()
}

func (s *GetReferenceFileResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetReferenceFileResponseBody) GetData() *GetReferenceFileResponseBodyData {
	return s.Data
}

func (s *GetReferenceFileResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetReferenceFileResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetReferenceFileResponseBody) SetCode(v string) *GetReferenceFileResponseBody {
	s.Code = &v
	return s
}

func (s *GetReferenceFileResponseBody) SetData(v *GetReferenceFileResponseBodyData) *GetReferenceFileResponseBody {
	s.Data = v
	return s
}

func (s *GetReferenceFileResponseBody) SetMessage(v string) *GetReferenceFileResponseBody {
	s.Message = &v
	return s
}

func (s *GetReferenceFileResponseBody) SetRequestId(v string) *GetReferenceFileResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetReferenceFileResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetReferenceFileResponseBodyData struct {
	// The temporary HTTPS download URL returned in the details query. The URL is valid for 5 minutes. This parameter may be empty if the file is not uploaded successfully.
	//
	// example:
	//
	// https://example.com/knowledge.md
	ContentUrl *string `json:"ContentUrl,omitempty" xml:"ContentUrl,omitempty"`
	// The creation time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1794787200000
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The name of the reference file within the object, excluding the directory path.
	//
	// example:
	//
	// knowledge.md
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The actual size of the file in bytes.
	//
	// example:
	//
	// 1024
	FileSize *int64 `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
	// The modification time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1794787200000
	ModifyTime *int64 `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The ID of the node or workflow.
	//
	// example:
	//
	// node-id
	ObjectId *string `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// 23620
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The upload status. Valid values: Uploading (in progress), Uploaded (succeeded), and Failed (failed).
	//
	// example:
	//
	// Uploaded
	UploadingStatus *string `json:"UploadingStatus,omitempty" xml:"UploadingStatus,omitempty"`
}

func (s GetReferenceFileResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetReferenceFileResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetReferenceFileResponseBodyData) GetContentUrl() *string {
	return s.ContentUrl
}

func (s *GetReferenceFileResponseBodyData) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetReferenceFileResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *GetReferenceFileResponseBodyData) GetFileSize() *int64 {
	return s.FileSize
}

func (s *GetReferenceFileResponseBodyData) GetModifyTime() *int64 {
	return s.ModifyTime
}

func (s *GetReferenceFileResponseBodyData) GetObjectId() *string {
	return s.ObjectId
}

func (s *GetReferenceFileResponseBodyData) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetReferenceFileResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *GetReferenceFileResponseBodyData) GetUploadingStatus() *string {
	return s.UploadingStatus
}

func (s *GetReferenceFileResponseBodyData) SetContentUrl(v string) *GetReferenceFileResponseBodyData {
	s.ContentUrl = &v
	return s
}

func (s *GetReferenceFileResponseBodyData) SetCreateTime(v int64) *GetReferenceFileResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *GetReferenceFileResponseBodyData) SetFileName(v string) *GetReferenceFileResponseBodyData {
	s.FileName = &v
	return s
}

func (s *GetReferenceFileResponseBodyData) SetFileSize(v int64) *GetReferenceFileResponseBodyData {
	s.FileSize = &v
	return s
}

func (s *GetReferenceFileResponseBodyData) SetModifyTime(v int64) *GetReferenceFileResponseBodyData {
	s.ModifyTime = &v
	return s
}

func (s *GetReferenceFileResponseBodyData) SetObjectId(v string) *GetReferenceFileResponseBodyData {
	s.ObjectId = &v
	return s
}

func (s *GetReferenceFileResponseBodyData) SetProjectId(v int64) *GetReferenceFileResponseBodyData {
	s.ProjectId = &v
	return s
}

func (s *GetReferenceFileResponseBodyData) SetRegionId(v string) *GetReferenceFileResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *GetReferenceFileResponseBodyData) SetUploadingStatus(v string) *GetReferenceFileResponseBodyData {
	s.UploadingStatus = &v
	return s
}

func (s *GetReferenceFileResponseBodyData) Validate() error {
	return dara.Validate(s)
}

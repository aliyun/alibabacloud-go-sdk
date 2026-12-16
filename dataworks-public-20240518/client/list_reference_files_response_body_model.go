// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListReferenceFilesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListReferenceFilesResponseBody
	GetCode() *string
	SetData(v *ListReferenceFilesResponseBodyData) *ListReferenceFilesResponseBody
	GetData() *ListReferenceFilesResponseBodyData
	SetMessage(v string) *ListReferenceFilesResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListReferenceFilesResponseBody
	GetRequestId() *string
}

type ListReferenceFilesResponseBody struct {
	// The BFF response code. The string value `200` indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The pagination result of the reference files.
	//
	// example:
	//
	// {"TotalCount":1,"ReferenceFiles":[{"FileName":"knowledge.md"}]}
	Data *ListReferenceFilesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The BFF response message. This parameter may be empty if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 0000-ABCD-1234
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListReferenceFilesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListReferenceFilesResponseBody) GoString() string {
	return s.String()
}

func (s *ListReferenceFilesResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListReferenceFilesResponseBody) GetData() *ListReferenceFilesResponseBodyData {
	return s.Data
}

func (s *ListReferenceFilesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListReferenceFilesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListReferenceFilesResponseBody) SetCode(v string) *ListReferenceFilesResponseBody {
	s.Code = &v
	return s
}

func (s *ListReferenceFilesResponseBody) SetData(v *ListReferenceFilesResponseBodyData) *ListReferenceFilesResponseBody {
	s.Data = v
	return s
}

func (s *ListReferenceFilesResponseBody) SetMessage(v string) *ListReferenceFilesResponseBody {
	s.Message = &v
	return s
}

func (s *ListReferenceFilesResponseBody) SetRequestId(v string) *ListReferenceFilesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListReferenceFilesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListReferenceFilesResponseBodyData struct {
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The current page size.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The list of reference files.
	//
	// example:
	//
	// [{"FileName":"knowledge.md","UploadingStatus":"Uploaded"}]
	ReferenceFiles []*ListReferenceFilesResponseBodyDataReferenceFiles `json:"ReferenceFiles,omitempty" xml:"ReferenceFiles,omitempty" type:"Repeated"`
	// The total number of reference files.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListReferenceFilesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListReferenceFilesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListReferenceFilesResponseBodyData) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListReferenceFilesResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListReferenceFilesResponseBodyData) GetReferenceFiles() []*ListReferenceFilesResponseBodyDataReferenceFiles {
	return s.ReferenceFiles
}

func (s *ListReferenceFilesResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListReferenceFilesResponseBodyData) SetPageNumber(v int32) *ListReferenceFilesResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListReferenceFilesResponseBodyData) SetPageSize(v int32) *ListReferenceFilesResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListReferenceFilesResponseBodyData) SetReferenceFiles(v []*ListReferenceFilesResponseBodyDataReferenceFiles) *ListReferenceFilesResponseBodyData {
	s.ReferenceFiles = v
	return s
}

func (s *ListReferenceFilesResponseBodyData) SetTotalCount(v int64) *ListReferenceFilesResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListReferenceFilesResponseBodyData) Validate() error {
	if s.ReferenceFiles != nil {
		for _, item := range s.ReferenceFiles {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListReferenceFilesResponseBodyDataReferenceFiles struct {
	// The temporary HTTPS download URL returned by the detail query. The URL is valid for 5 minutes. This parameter may be empty if the file is not uploaded successfully.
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
	// The name of the reference file in the object, excluding the directory.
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
	// The ID of the workspace.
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
	// The upload status. Valid values: Uploading (processing), Uploaded (succeeded), and Failed (failed).
	//
	// example:
	//
	// Uploaded
	UploadingStatus *string `json:"UploadingStatus,omitempty" xml:"UploadingStatus,omitempty"`
}

func (s ListReferenceFilesResponseBodyDataReferenceFiles) String() string {
	return dara.Prettify(s)
}

func (s ListReferenceFilesResponseBodyDataReferenceFiles) GoString() string {
	return s.String()
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) GetContentUrl() *string {
	return s.ContentUrl
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) GetFileName() *string {
	return s.FileName
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) GetFileSize() *int64 {
	return s.FileSize
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) GetModifyTime() *int64 {
	return s.ModifyTime
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) GetObjectId() *string {
	return s.ObjectId
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) GetRegionId() *string {
	return s.RegionId
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) GetUploadingStatus() *string {
	return s.UploadingStatus
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) SetContentUrl(v string) *ListReferenceFilesResponseBodyDataReferenceFiles {
	s.ContentUrl = &v
	return s
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) SetCreateTime(v int64) *ListReferenceFilesResponseBodyDataReferenceFiles {
	s.CreateTime = &v
	return s
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) SetFileName(v string) *ListReferenceFilesResponseBodyDataReferenceFiles {
	s.FileName = &v
	return s
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) SetFileSize(v int64) *ListReferenceFilesResponseBodyDataReferenceFiles {
	s.FileSize = &v
	return s
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) SetModifyTime(v int64) *ListReferenceFilesResponseBodyDataReferenceFiles {
	s.ModifyTime = &v
	return s
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) SetObjectId(v string) *ListReferenceFilesResponseBodyDataReferenceFiles {
	s.ObjectId = &v
	return s
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) SetProjectId(v int64) *ListReferenceFilesResponseBodyDataReferenceFiles {
	s.ProjectId = &v
	return s
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) SetRegionId(v string) *ListReferenceFilesResponseBodyDataReferenceFiles {
	s.RegionId = &v
	return s
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) SetUploadingStatus(v string) *ListReferenceFilesResponseBodyDataReferenceFiles {
	s.UploadingStatus = &v
	return s
}

func (s *ListReferenceFilesResponseBodyDataReferenceFiles) Validate() error {
	return dara.Validate(s)
}

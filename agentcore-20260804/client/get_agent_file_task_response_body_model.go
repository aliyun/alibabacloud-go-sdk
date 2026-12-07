// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentFileTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetAgentFileTaskResponseBody
	GetCode() *string
	SetData(v *GetAgentFileTaskResponseBodyData) *GetAgentFileTaskResponseBody
	GetData() *GetAgentFileTaskResponseBodyData
	SetHttpStatusCode(v int32) *GetAgentFileTaskResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetAgentFileTaskResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetAgentFileTaskResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetAgentFileTaskResponseBody
	GetSuccess() *bool
}

type GetAgentFileTaskResponseBody struct {
	// The business result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business result of querying the agent file task.
	Data *GetAgentFileTaskResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code returned by the operation.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The result message of the call.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request, which can be used to locate the call record.
	//
	// example:
	//
	// req-example
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the call was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetAgentFileTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFileTaskResponseBody) GoString() string {
	return s.String()
}

func (s *GetAgentFileTaskResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetAgentFileTaskResponseBody) GetData() *GetAgentFileTaskResponseBodyData {
	return s.Data
}

func (s *GetAgentFileTaskResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetAgentFileTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetAgentFileTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAgentFileTaskResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetAgentFileTaskResponseBody) SetCode(v string) *GetAgentFileTaskResponseBody {
	s.Code = &v
	return s
}

func (s *GetAgentFileTaskResponseBody) SetData(v *GetAgentFileTaskResponseBodyData) *GetAgentFileTaskResponseBody {
	s.Data = v
	return s
}

func (s *GetAgentFileTaskResponseBody) SetHttpStatusCode(v int32) *GetAgentFileTaskResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetAgentFileTaskResponseBody) SetMessage(v string) *GetAgentFileTaskResponseBody {
	s.Message = &v
	return s
}

func (s *GetAgentFileTaskResponseBody) SetRequestId(v string) *GetAgentFileTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAgentFileTaskResponseBody) SetSuccess(v bool) *GetAgentFileTaskResponseBody {
	s.Success = &v
	return s
}

func (s *GetAgentFileTaskResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentFileTaskResponseBodyData struct {
	// The information about the downloadable file or archive, including the temporary URL, file name, size, and expiration time.
	Download *GetAgentFileTaskResponseBodyDataDownload `json:"download,omitempty" xml:"download,omitempty" type:"Struct"`
	// The business error code returned when the task fails.
	//
	// example:
	//
	// ACCESS_DENIED
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The number of bytes published to the destination space. This parameter is empty when the progress is unknown.
	//
	// example:
	//
	// 128
	PublishedBytes *int64 `json:"publishedBytes,omitempty" xml:"publishedBytes,omitempty"`
	// The list of deletion results returned for the selected items.
	Results []*GetAgentFileTaskResponseBodyDataResults `json:"results,omitempty" xml:"results,omitempty" type:"Repeated"`
	// The execution status of the current task.
	//
	// example:
	//
	// PUBLISHING
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// The ID of the asynchronous task. Call GetAgentFileTask in the same file space to query the progress and results.
	//
	// example:
	//
	// tu1
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The task type, which is used to distinguish between file upload, archive download, and recursive deletion.
	//
	// example:
	//
	// UPLOAD
	TaskType *string `json:"taskType,omitempty" xml:"taskType,omitempty"`
	// The total number of bytes of the files in the upload task.
	//
	// example:
	//
	// 256
	TotalBytes *int64 `json:"totalBytes,omitempty" xml:"totalBytes,omitempty"`
	// The upload session ID of a single file, which is used to commit and publish or stop the upload.
	//
	// example:
	//
	// u1
	UploadId *string `json:"uploadId,omitempty" xml:"uploadId,omitempty"`
}

func (s GetAgentFileTaskResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFileTaskResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAgentFileTaskResponseBodyData) GetDownload() *GetAgentFileTaskResponseBodyDataDownload {
	return s.Download
}

func (s *GetAgentFileTaskResponseBodyData) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetAgentFileTaskResponseBodyData) GetPublishedBytes() *int64 {
	return s.PublishedBytes
}

func (s *GetAgentFileTaskResponseBodyData) GetResults() []*GetAgentFileTaskResponseBodyDataResults {
	return s.Results
}

func (s *GetAgentFileTaskResponseBodyData) GetState() *string {
	return s.State
}

func (s *GetAgentFileTaskResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *GetAgentFileTaskResponseBodyData) GetTaskType() *string {
	return s.TaskType
}

func (s *GetAgentFileTaskResponseBodyData) GetTotalBytes() *int64 {
	return s.TotalBytes
}

func (s *GetAgentFileTaskResponseBodyData) GetUploadId() *string {
	return s.UploadId
}

func (s *GetAgentFileTaskResponseBodyData) SetDownload(v *GetAgentFileTaskResponseBodyDataDownload) *GetAgentFileTaskResponseBodyData {
	s.Download = v
	return s
}

func (s *GetAgentFileTaskResponseBodyData) SetErrorCode(v string) *GetAgentFileTaskResponseBodyData {
	s.ErrorCode = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyData) SetPublishedBytes(v int64) *GetAgentFileTaskResponseBodyData {
	s.PublishedBytes = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyData) SetResults(v []*GetAgentFileTaskResponseBodyDataResults) *GetAgentFileTaskResponseBodyData {
	s.Results = v
	return s
}

func (s *GetAgentFileTaskResponseBodyData) SetState(v string) *GetAgentFileTaskResponseBodyData {
	s.State = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyData) SetTaskId(v string) *GetAgentFileTaskResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyData) SetTaskType(v string) *GetAgentFileTaskResponseBodyData {
	s.TaskType = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyData) SetTotalBytes(v int64) *GetAgentFileTaskResponseBodyData {
	s.TotalBytes = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyData) SetUploadId(v string) *GetAgentFileTaskResponseBodyData {
	s.UploadId = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyData) Validate() error {
	if s.Download != nil {
		if err := s.Download.Validate(); err != nil {
			return err
		}
	}
	if s.Results != nil {
		for _, item := range s.Results {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAgentFileTaskResponseBodyDataDownload struct {
	// The expiration time of the session or temporary URL, in RFC 3339 format.
	//
	// example:
	//
	// 2026-11-30T02:30:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// The recommended file name for downloading.
	//
	// example:
	//
	// notes.txt
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The size of the file, in bytes.
	//
	// example:
	//
	// 256
	SizeBytes *int64 `json:"sizeBytes,omitempty" xml:"sizeBytes,omitempty"`
	// The short-term download URL of the file or archive.
	//
	// example:
	//
	// https://files.example.invalid/d/f1
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s GetAgentFileTaskResponseBodyDataDownload) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFileTaskResponseBodyDataDownload) GoString() string {
	return s.String()
}

func (s *GetAgentFileTaskResponseBodyDataDownload) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *GetAgentFileTaskResponseBodyDataDownload) GetName() *string {
	return s.Name
}

func (s *GetAgentFileTaskResponseBodyDataDownload) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *GetAgentFileTaskResponseBodyDataDownload) GetUrl() *string {
	return s.Url
}

func (s *GetAgentFileTaskResponseBodyDataDownload) SetExpiresAt(v string) *GetAgentFileTaskResponseBodyDataDownload {
	s.ExpiresAt = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyDataDownload) SetName(v string) *GetAgentFileTaskResponseBodyDataDownload {
	s.Name = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyDataDownload) SetSizeBytes(v int64) *GetAgentFileTaskResponseBodyDataDownload {
	s.SizeBytes = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyDataDownload) SetUrl(v string) *GetAgentFileTaskResponseBodyDataDownload {
	s.Url = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyDataDownload) Validate() error {
	return dara.Validate(s)
}

type GetAgentFileTaskResponseBodyDataResults struct {
	// The business error code returned when the deletion of the item fails.
	//
	// example:
	//
	// ACCESS_DENIED
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The list of paths that failed to be deleted during recursive deletion.
	FailedPaths []*string `json:"failedPaths,omitempty" xml:"failedPaths,omitempty" type:"Repeated"`
	// The path of the item in the selected file space. Directory paths end with a forward slash (/).
	//
	// example:
	//
	// /data/notes.txt
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The deletion result status of a single item.
	//
	// example:
	//
	// DELETED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetAgentFileTaskResponseBodyDataResults) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFileTaskResponseBodyDataResults) GoString() string {
	return s.String()
}

func (s *GetAgentFileTaskResponseBodyDataResults) GetCode() *string {
	return s.Code
}

func (s *GetAgentFileTaskResponseBodyDataResults) GetFailedPaths() []*string {
	return s.FailedPaths
}

func (s *GetAgentFileTaskResponseBodyDataResults) GetPath() *string {
	return s.Path
}

func (s *GetAgentFileTaskResponseBodyDataResults) GetStatus() *string {
	return s.Status
}

func (s *GetAgentFileTaskResponseBodyDataResults) SetCode(v string) *GetAgentFileTaskResponseBodyDataResults {
	s.Code = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyDataResults) SetFailedPaths(v []*string) *GetAgentFileTaskResponseBodyDataResults {
	s.FailedPaths = v
	return s
}

func (s *GetAgentFileTaskResponseBodyDataResults) SetPath(v string) *GetAgentFileTaskResponseBodyDataResults {
	s.Path = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyDataResults) SetStatus(v string) *GetAgentFileTaskResponseBodyDataResults {
	s.Status = &v
	return s
}

func (s *GetAgentFileTaskResponseBodyDataResults) Validate() error {
	return dara.Validate(s)
}

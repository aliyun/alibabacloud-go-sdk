// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentFileDownloadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateAgentFileDownloadResponseBody
	GetCode() *string
	SetData(v *CreateAgentFileDownloadResponseBodyData) *CreateAgentFileDownloadResponseBody
	GetData() *CreateAgentFileDownloadResponseBodyData
	SetHttpStatusCode(v int32) *CreateAgentFileDownloadResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateAgentFileDownloadResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateAgentFileDownloadResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateAgentFileDownloadResponseBody
	GetSuccess() *bool
}

type CreateAgentFileDownloadResponseBody struct {
	// The business result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business result of the agent file download request.
	Data *CreateAgentFileDownloadResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code returned by the operation.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The result description of the call.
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

func (s CreateAgentFileDownloadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileDownloadResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAgentFileDownloadResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateAgentFileDownloadResponseBody) GetData() *CreateAgentFileDownloadResponseBodyData {
	return s.Data
}

func (s *CreateAgentFileDownloadResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateAgentFileDownloadResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateAgentFileDownloadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAgentFileDownloadResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateAgentFileDownloadResponseBody) SetCode(v string) *CreateAgentFileDownloadResponseBody {
	s.Code = &v
	return s
}

func (s *CreateAgentFileDownloadResponseBody) SetData(v *CreateAgentFileDownloadResponseBodyData) *CreateAgentFileDownloadResponseBody {
	s.Data = v
	return s
}

func (s *CreateAgentFileDownloadResponseBody) SetHttpStatusCode(v int32) *CreateAgentFileDownloadResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateAgentFileDownloadResponseBody) SetMessage(v string) *CreateAgentFileDownloadResponseBody {
	s.Message = &v
	return s
}

func (s *CreateAgentFileDownloadResponseBody) SetRequestId(v string) *CreateAgentFileDownloadResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAgentFileDownloadResponseBody) SetSuccess(v bool) *CreateAgentFileDownloadResponseBody {
	s.Success = &v
	return s
}

func (s *CreateAgentFileDownloadResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAgentFileDownloadResponseBodyData struct {
	// The information about the downloadable file or archive, including the temporary URL, file name, size, and expiration time.
	Download *CreateAgentFileDownloadResponseBodyDataDownload `json:"download,omitempty" xml:"download,omitempty" type:"Struct"`
	// The download mode. DIRECT indicates that the download URL is returned directly for a single file. TASK indicates that an archive task is returned for packaged downloads.
	//
	// example:
	//
	// DIRECT
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The ID of the asynchronous task. You can call the GetAgentFileTask operation in the same file space to query the progress and result.
	//
	// example:
	//
	// ta1
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s CreateAgentFileDownloadResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileDownloadResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateAgentFileDownloadResponseBodyData) GetDownload() *CreateAgentFileDownloadResponseBodyDataDownload {
	return s.Download
}

func (s *CreateAgentFileDownloadResponseBodyData) GetMode() *string {
	return s.Mode
}

func (s *CreateAgentFileDownloadResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateAgentFileDownloadResponseBodyData) SetDownload(v *CreateAgentFileDownloadResponseBodyDataDownload) *CreateAgentFileDownloadResponseBodyData {
	s.Download = v
	return s
}

func (s *CreateAgentFileDownloadResponseBodyData) SetMode(v string) *CreateAgentFileDownloadResponseBodyData {
	s.Mode = &v
	return s
}

func (s *CreateAgentFileDownloadResponseBodyData) SetTaskId(v string) *CreateAgentFileDownloadResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *CreateAgentFileDownloadResponseBodyData) Validate() error {
	if s.Download != nil {
		if err := s.Download.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAgentFileDownloadResponseBodyDataDownload struct {
	// The expiration time of the session or temporary URL, in RFC 3339 format.
	//
	// example:
	//
	// 2026-11-30T02:30:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// The recommended file name for the download.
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

func (s CreateAgentFileDownloadResponseBodyDataDownload) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileDownloadResponseBodyDataDownload) GoString() string {
	return s.String()
}

func (s *CreateAgentFileDownloadResponseBodyDataDownload) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *CreateAgentFileDownloadResponseBodyDataDownload) GetName() *string {
	return s.Name
}

func (s *CreateAgentFileDownloadResponseBodyDataDownload) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *CreateAgentFileDownloadResponseBodyDataDownload) GetUrl() *string {
	return s.Url
}

func (s *CreateAgentFileDownloadResponseBodyDataDownload) SetExpiresAt(v string) *CreateAgentFileDownloadResponseBodyDataDownload {
	s.ExpiresAt = &v
	return s
}

func (s *CreateAgentFileDownloadResponseBodyDataDownload) SetName(v string) *CreateAgentFileDownloadResponseBodyDataDownload {
	s.Name = &v
	return s
}

func (s *CreateAgentFileDownloadResponseBodyDataDownload) SetSizeBytes(v int64) *CreateAgentFileDownloadResponseBodyDataDownload {
	s.SizeBytes = &v
	return s
}

func (s *CreateAgentFileDownloadResponseBodyDataDownload) SetUrl(v string) *CreateAgentFileDownloadResponseBodyDataDownload {
	s.Url = &v
	return s
}

func (s *CreateAgentFileDownloadResponseBodyDataDownload) Validate() error {
	return dara.Validate(s)
}

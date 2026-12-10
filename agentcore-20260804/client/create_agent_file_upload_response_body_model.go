// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentFileUploadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateAgentFileUploadResponseBody
	GetCode() *string
	SetData(v *CreateAgentFileUploadResponseBodyData) *CreateAgentFileUploadResponseBody
	GetData() *CreateAgentFileUploadResponseBodyData
	SetHttpStatusCode(v int32) *CreateAgentFileUploadResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateAgentFileUploadResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateAgentFileUploadResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateAgentFileUploadResponseBody
	GetSuccess() *bool
}

type CreateAgentFileUploadResponseBody struct {
	// The business result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business result of the agent file upload request.
	Data *CreateAgentFileUploadResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// Indicates whether the call is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateAgentFileUploadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileUploadResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAgentFileUploadResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateAgentFileUploadResponseBody) GetData() *CreateAgentFileUploadResponseBodyData {
	return s.Data
}

func (s *CreateAgentFileUploadResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateAgentFileUploadResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateAgentFileUploadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAgentFileUploadResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateAgentFileUploadResponseBody) SetCode(v string) *CreateAgentFileUploadResponseBody {
	s.Code = &v
	return s
}

func (s *CreateAgentFileUploadResponseBody) SetData(v *CreateAgentFileUploadResponseBodyData) *CreateAgentFileUploadResponseBody {
	s.Data = v
	return s
}

func (s *CreateAgentFileUploadResponseBody) SetHttpStatusCode(v int32) *CreateAgentFileUploadResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateAgentFileUploadResponseBody) SetMessage(v string) *CreateAgentFileUploadResponseBody {
	s.Message = &v
	return s
}

func (s *CreateAgentFileUploadResponseBody) SetRequestId(v string) *CreateAgentFileUploadResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAgentFileUploadResponseBody) SetSuccess(v bool) *CreateAgentFileUploadResponseBody {
	s.Success = &v
	return s
}

func (s *CreateAgentFileUploadResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAgentFileUploadResponseBodyData struct {
	// The upload sessions returned for each file, corresponding to the clientFileId in the request.
	Files []*CreateAgentFileUploadResponseBodyDataFiles `json:"files,omitempty" xml:"files,omitempty" type:"Repeated"`
}

func (s CreateAgentFileUploadResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileUploadResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateAgentFileUploadResponseBodyData) GetFiles() []*CreateAgentFileUploadResponseBodyDataFiles {
	return s.Files
}

func (s *CreateAgentFileUploadResponseBodyData) SetFiles(v []*CreateAgentFileUploadResponseBodyDataFiles) *CreateAgentFileUploadResponseBodyData {
	s.Files = v
	return s
}

func (s *CreateAgentFileUploadResponseBodyData) Validate() error {
	if s.Files != nil {
		for _, item := range s.Files {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateAgentFileUploadResponseBodyDataFiles struct {
	// The unique identifier assigned to the file by the caller in this batch upload, used to match the returned upload session.
	//
	// example:
	//
	// f1
	ClientFileId *string `json:"clientFileId,omitempty" xml:"clientFileId,omitempty"`
	// The expiration time of the session or temporary address, in RFC 3339 format.
	//
	// example:
	//
	// 2026-11-30T02:30:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// The temporary direct upload information for the current file, including the address, request method, request headers, and commit credentials.
	Staging *CreateAgentFileUploadResponseBodyDataFilesStaging `json:"staging,omitempty" xml:"staging,omitempty" type:"Struct"`
	// The state of the current file upload session.
	//
	// example:
	//
	// STAGING
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// The asynchronous task ID. Call GetAgentFileTask in the same file space to query the progress and result.
	//
	// example:
	//
	// tu1
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The upload session ID of a single file, which is used to submit, publish, or stop the upload.
	//
	// example:
	//
	// u1
	UploadId *string `json:"uploadId,omitempty" xml:"uploadId,omitempty"`
}

func (s CreateAgentFileUploadResponseBodyDataFiles) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileUploadResponseBodyDataFiles) GoString() string {
	return s.String()
}

func (s *CreateAgentFileUploadResponseBodyDataFiles) GetClientFileId() *string {
	return s.ClientFileId
}

func (s *CreateAgentFileUploadResponseBodyDataFiles) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *CreateAgentFileUploadResponseBodyDataFiles) GetStaging() *CreateAgentFileUploadResponseBodyDataFilesStaging {
	return s.Staging
}

func (s *CreateAgentFileUploadResponseBodyDataFiles) GetState() *string {
	return s.State
}

func (s *CreateAgentFileUploadResponseBodyDataFiles) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateAgentFileUploadResponseBodyDataFiles) GetUploadId() *string {
	return s.UploadId
}

func (s *CreateAgentFileUploadResponseBodyDataFiles) SetClientFileId(v string) *CreateAgentFileUploadResponseBodyDataFiles {
	s.ClientFileId = &v
	return s
}

func (s *CreateAgentFileUploadResponseBodyDataFiles) SetExpiresAt(v string) *CreateAgentFileUploadResponseBodyDataFiles {
	s.ExpiresAt = &v
	return s
}

func (s *CreateAgentFileUploadResponseBodyDataFiles) SetStaging(v *CreateAgentFileUploadResponseBodyDataFilesStaging) *CreateAgentFileUploadResponseBodyDataFiles {
	s.Staging = v
	return s
}

func (s *CreateAgentFileUploadResponseBodyDataFiles) SetState(v string) *CreateAgentFileUploadResponseBodyDataFiles {
	s.State = &v
	return s
}

func (s *CreateAgentFileUploadResponseBodyDataFiles) SetTaskId(v string) *CreateAgentFileUploadResponseBodyDataFiles {
	s.TaskId = &v
	return s
}

func (s *CreateAgentFileUploadResponseBodyDataFiles) SetUploadId(v string) *CreateAgentFileUploadResponseBodyDataFiles {
	s.UploadId = &v
	return s
}

func (s *CreateAgentFileUploadResponseBodyDataFiles) Validate() error {
	if s.Staging != nil {
		if err := s.Staging.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAgentFileUploadResponseBodyDataFilesStaging struct {
	// The channel identifier used for staging upload.
	//
	// example:
	//
	// OSS_STAGING
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// The expiration time of the session or temporary address, in RFC 3339 format.
	//
	// example:
	//
	// 2026-11-30T02:30:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// The request header key-value pairs that must be carried as-is during direct upload.
	//
	// example:
	//
	// {"Content-Type":"application/octet-stream"}
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The maximum number of bytes allowed for this staging upload.
	//
	// example:
	//
	// 256
	MaxSize *int64 `json:"maxSize,omitempty" xml:"maxSize,omitempty"`
	// The staging credential for the current upload session. Pass it back as-is when submitting for publication after the file is directly uploaded.
	//
	// example:
	//
	// ref-u1
	Receipt *string `json:"receipt,omitempty" xml:"receipt,omitempty"`
	// The HTTP method used for direct upload, subject to the return value of this session.
	//
	// example:
	//
	// PUT
	UploadMethod *string `json:"uploadMethod,omitempty" xml:"uploadMethod,omitempty"`
	// The short-term upload URL for the current file, which must be used before expiration.
	//
	// example:
	//
	// https://upload.example.invalid/staging/f1
	UploadUrl *string `json:"uploadUrl,omitempty" xml:"uploadUrl,omitempty"`
}

func (s CreateAgentFileUploadResponseBodyDataFilesStaging) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileUploadResponseBodyDataFilesStaging) GoString() string {
	return s.String()
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) GetChannel() *string {
	return s.Channel
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) GetMaxSize() *int64 {
	return s.MaxSize
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) GetReceipt() *string {
	return s.Receipt
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) GetUploadMethod() *string {
	return s.UploadMethod
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) GetUploadUrl() *string {
	return s.UploadUrl
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) SetChannel(v string) *CreateAgentFileUploadResponseBodyDataFilesStaging {
	s.Channel = &v
	return s
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) SetExpiresAt(v string) *CreateAgentFileUploadResponseBodyDataFilesStaging {
	s.ExpiresAt = &v
	return s
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) SetHeaders(v map[string]*string) *CreateAgentFileUploadResponseBodyDataFilesStaging {
	s.Headers = v
	return s
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) SetMaxSize(v int64) *CreateAgentFileUploadResponseBodyDataFilesStaging {
	s.MaxSize = &v
	return s
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) SetReceipt(v string) *CreateAgentFileUploadResponseBodyDataFilesStaging {
	s.Receipt = &v
	return s
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) SetUploadMethod(v string) *CreateAgentFileUploadResponseBodyDataFilesStaging {
	s.UploadMethod = &v
	return s
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) SetUploadUrl(v string) *CreateAgentFileUploadResponseBodyDataFilesStaging {
	s.UploadUrl = &v
	return s
}

func (s *CreateAgentFileUploadResponseBodyDataFilesStaging) Validate() error {
	return dara.Validate(s)
}

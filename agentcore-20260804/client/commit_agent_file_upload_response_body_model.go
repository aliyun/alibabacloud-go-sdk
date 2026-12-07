// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCommitAgentFileUploadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CommitAgentFileUploadResponseBody
	GetCode() *string
	SetData(v *CommitAgentFileUploadResponseBodyData) *CommitAgentFileUploadResponseBody
	GetData() *CommitAgentFileUploadResponseBodyData
	SetHttpStatusCode(v int32) *CommitAgentFileUploadResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CommitAgentFileUploadResponseBody
	GetMessage() *string
	SetRequestId(v string) *CommitAgentFileUploadResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CommitAgentFileUploadResponseBody
	GetSuccess() *bool
}

type CommitAgentFileUploadResponseBody struct {
	// The business result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business result of submitting the agent file upload.
	Data *CommitAgentFileUploadResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code returned by the operation.
	//
	// example:
	//
	// 202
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

func (s CommitAgentFileUploadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CommitAgentFileUploadResponseBody) GoString() string {
	return s.String()
}

func (s *CommitAgentFileUploadResponseBody) GetCode() *string {
	return s.Code
}

func (s *CommitAgentFileUploadResponseBody) GetData() *CommitAgentFileUploadResponseBodyData {
	return s.Data
}

func (s *CommitAgentFileUploadResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CommitAgentFileUploadResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CommitAgentFileUploadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CommitAgentFileUploadResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CommitAgentFileUploadResponseBody) SetCode(v string) *CommitAgentFileUploadResponseBody {
	s.Code = &v
	return s
}

func (s *CommitAgentFileUploadResponseBody) SetData(v *CommitAgentFileUploadResponseBodyData) *CommitAgentFileUploadResponseBody {
	s.Data = v
	return s
}

func (s *CommitAgentFileUploadResponseBody) SetHttpStatusCode(v int32) *CommitAgentFileUploadResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CommitAgentFileUploadResponseBody) SetMessage(v string) *CommitAgentFileUploadResponseBody {
	s.Message = &v
	return s
}

func (s *CommitAgentFileUploadResponseBody) SetRequestId(v string) *CommitAgentFileUploadResponseBody {
	s.RequestId = &v
	return s
}

func (s *CommitAgentFileUploadResponseBody) SetSuccess(v bool) *CommitAgentFileUploadResponseBody {
	s.Success = &v
	return s
}

func (s *CommitAgentFileUploadResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CommitAgentFileUploadResponseBodyData struct {
	// The state of the current file upload session.
	//
	// example:
	//
	// PUBLISHING
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// The asynchronous task ID. Call GetAgentFileTask in the same file space to query the progress and result.
	//
	// example:
	//
	// tu1
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The upload session ID of a single file, used to submit the publish request or stop the upload.
	//
	// example:
	//
	// u1
	UploadId *string `json:"uploadId,omitempty" xml:"uploadId,omitempty"`
}

func (s CommitAgentFileUploadResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CommitAgentFileUploadResponseBodyData) GoString() string {
	return s.String()
}

func (s *CommitAgentFileUploadResponseBodyData) GetState() *string {
	return s.State
}

func (s *CommitAgentFileUploadResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *CommitAgentFileUploadResponseBodyData) GetUploadId() *string {
	return s.UploadId
}

func (s *CommitAgentFileUploadResponseBodyData) SetState(v string) *CommitAgentFileUploadResponseBodyData {
	s.State = &v
	return s
}

func (s *CommitAgentFileUploadResponseBodyData) SetTaskId(v string) *CommitAgentFileUploadResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *CommitAgentFileUploadResponseBodyData) SetUploadId(v string) *CommitAgentFileUploadResponseBodyData {
	s.UploadId = &v
	return s
}

func (s *CommitAgentFileUploadResponseBodyData) Validate() error {
	return dara.Validate(s)
}

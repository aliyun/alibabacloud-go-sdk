// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelAgentFileUploadResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CancelAgentFileUploadResponseBody
	GetCode() *string
	SetData(v *CancelAgentFileUploadResponseBodyData) *CancelAgentFileUploadResponseBody
	GetData() *CancelAgentFileUploadResponseBodyData
	SetHttpStatusCode(v int32) *CancelAgentFileUploadResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CancelAgentFileUploadResponseBody
	GetMessage() *string
	SetRequestId(v string) *CancelAgentFileUploadResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CancelAgentFileUploadResponseBody
	GetSuccess() *bool
}

type CancelAgentFileUploadResponseBody struct {
	// The business result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business result of stopping the agent file upload.
	Data *CancelAgentFileUploadResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code returned by the operation.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The description of the call result.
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

func (s CancelAgentFileUploadResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CancelAgentFileUploadResponseBody) GoString() string {
	return s.String()
}

func (s *CancelAgentFileUploadResponseBody) GetCode() *string {
	return s.Code
}

func (s *CancelAgentFileUploadResponseBody) GetData() *CancelAgentFileUploadResponseBodyData {
	return s.Data
}

func (s *CancelAgentFileUploadResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CancelAgentFileUploadResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CancelAgentFileUploadResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CancelAgentFileUploadResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CancelAgentFileUploadResponseBody) SetCode(v string) *CancelAgentFileUploadResponseBody {
	s.Code = &v
	return s
}

func (s *CancelAgentFileUploadResponseBody) SetData(v *CancelAgentFileUploadResponseBodyData) *CancelAgentFileUploadResponseBody {
	s.Data = v
	return s
}

func (s *CancelAgentFileUploadResponseBody) SetHttpStatusCode(v int32) *CancelAgentFileUploadResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CancelAgentFileUploadResponseBody) SetMessage(v string) *CancelAgentFileUploadResponseBody {
	s.Message = &v
	return s
}

func (s *CancelAgentFileUploadResponseBody) SetRequestId(v string) *CancelAgentFileUploadResponseBody {
	s.RequestId = &v
	return s
}

func (s *CancelAgentFileUploadResponseBody) SetSuccess(v bool) *CancelAgentFileUploadResponseBody {
	s.Success = &v
	return s
}

func (s *CancelAgentFileUploadResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CancelAgentFileUploadResponseBodyData struct {
	// The state of the current file upload session.
	//
	// example:
	//
	// PUBLISHING
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// The ID of the asynchronous task. You can call the GetAgentFileTask operation in the same file space to query the progress and result.
	//
	// example:
	//
	// tu1
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The ID of the upload session for a single file, used to submit and publish or stop the upload.
	//
	// example:
	//
	// u1
	UploadId *string `json:"uploadId,omitempty" xml:"uploadId,omitempty"`
}

func (s CancelAgentFileUploadResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CancelAgentFileUploadResponseBodyData) GoString() string {
	return s.String()
}

func (s *CancelAgentFileUploadResponseBodyData) GetState() *string {
	return s.State
}

func (s *CancelAgentFileUploadResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *CancelAgentFileUploadResponseBodyData) GetUploadId() *string {
	return s.UploadId
}

func (s *CancelAgentFileUploadResponseBodyData) SetState(v string) *CancelAgentFileUploadResponseBodyData {
	s.State = &v
	return s
}

func (s *CancelAgentFileUploadResponseBodyData) SetTaskId(v string) *CancelAgentFileUploadResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *CancelAgentFileUploadResponseBodyData) SetUploadId(v string) *CancelAgentFileUploadResponseBodyData {
	s.UploadId = &v
	return s
}

func (s *CancelAgentFileUploadResponseBodyData) Validate() error {
	return dara.Validate(s)
}

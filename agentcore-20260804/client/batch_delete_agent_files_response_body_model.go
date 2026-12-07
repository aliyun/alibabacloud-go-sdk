// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchDeleteAgentFilesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *BatchDeleteAgentFilesResponseBody
	GetCode() *string
	SetData(v *BatchDeleteAgentFilesResponseBodyData) *BatchDeleteAgentFilesResponseBody
	GetData() *BatchDeleteAgentFilesResponseBodyData
	SetHttpStatusCode(v int32) *BatchDeleteAgentFilesResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *BatchDeleteAgentFilesResponseBody
	GetMessage() *string
	SetRequestId(v string) *BatchDeleteAgentFilesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *BatchDeleteAgentFilesResponseBody
	GetSuccess() *bool
}

type BatchDeleteAgentFilesResponseBody struct {
	// The service result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business result of deleting agent files or directories.
	Data *BatchDeleteAgentFilesResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s BatchDeleteAgentFilesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteAgentFilesResponseBody) GoString() string {
	return s.String()
}

func (s *BatchDeleteAgentFilesResponseBody) GetCode() *string {
	return s.Code
}

func (s *BatchDeleteAgentFilesResponseBody) GetData() *BatchDeleteAgentFilesResponseBodyData {
	return s.Data
}

func (s *BatchDeleteAgentFilesResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *BatchDeleteAgentFilesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *BatchDeleteAgentFilesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BatchDeleteAgentFilesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *BatchDeleteAgentFilesResponseBody) SetCode(v string) *BatchDeleteAgentFilesResponseBody {
	s.Code = &v
	return s
}

func (s *BatchDeleteAgentFilesResponseBody) SetData(v *BatchDeleteAgentFilesResponseBodyData) *BatchDeleteAgentFilesResponseBody {
	s.Data = v
	return s
}

func (s *BatchDeleteAgentFilesResponseBody) SetHttpStatusCode(v int32) *BatchDeleteAgentFilesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *BatchDeleteAgentFilesResponseBody) SetMessage(v string) *BatchDeleteAgentFilesResponseBody {
	s.Message = &v
	return s
}

func (s *BatchDeleteAgentFilesResponseBody) SetRequestId(v string) *BatchDeleteAgentFilesResponseBody {
	s.RequestId = &v
	return s
}

func (s *BatchDeleteAgentFilesResponseBody) SetSuccess(v bool) *BatchDeleteAgentFilesResponseBody {
	s.Success = &v
	return s
}

func (s *BatchDeleteAgentFilesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchDeleteAgentFilesResponseBodyData struct {
	// The processing mode. Valid values: DONE (the deletion is completed) and TASK (the deletion is processed asynchronously).
	//
	// example:
	//
	// DONE
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The list of deletion results returned for each selected item.
	Results []*BatchDeleteAgentFilesResponseBodyDataResults `json:"results,omitempty" xml:"results,omitempty" type:"Repeated"`
	// The overall status of the deletion.
	//
	// example:
	//
	// SUCCEEDED
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// The ID of the asynchronous task. You can call the GetAgentFileTask operation in the same file space to query the progress and result.
	//
	// example:
	//
	// td1
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s BatchDeleteAgentFilesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteAgentFilesResponseBodyData) GoString() string {
	return s.String()
}

func (s *BatchDeleteAgentFilesResponseBodyData) GetMode() *string {
	return s.Mode
}

func (s *BatchDeleteAgentFilesResponseBodyData) GetResults() []*BatchDeleteAgentFilesResponseBodyDataResults {
	return s.Results
}

func (s *BatchDeleteAgentFilesResponseBodyData) GetState() *string {
	return s.State
}

func (s *BatchDeleteAgentFilesResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *BatchDeleteAgentFilesResponseBodyData) SetMode(v string) *BatchDeleteAgentFilesResponseBodyData {
	s.Mode = &v
	return s
}

func (s *BatchDeleteAgentFilesResponseBodyData) SetResults(v []*BatchDeleteAgentFilesResponseBodyDataResults) *BatchDeleteAgentFilesResponseBodyData {
	s.Results = v
	return s
}

func (s *BatchDeleteAgentFilesResponseBodyData) SetState(v string) *BatchDeleteAgentFilesResponseBodyData {
	s.State = &v
	return s
}

func (s *BatchDeleteAgentFilesResponseBodyData) SetTaskId(v string) *BatchDeleteAgentFilesResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *BatchDeleteAgentFilesResponseBodyData) Validate() error {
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

type BatchDeleteAgentFilesResponseBodyDataResults struct {
	// The service error code returned when the deletion of the item fails.
	//
	// example:
	//
	// ACCESS_DENIED
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The list of paths that failed to be deleted during recursive deletion.
	FailedPaths []*string `json:"failedPaths,omitempty" xml:"failedPaths,omitempty" type:"Repeated"`
	// The path of the item in the selected file space. A directory path must end with a forward slash (/).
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

func (s BatchDeleteAgentFilesResponseBodyDataResults) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteAgentFilesResponseBodyDataResults) GoString() string {
	return s.String()
}

func (s *BatchDeleteAgentFilesResponseBodyDataResults) GetCode() *string {
	return s.Code
}

func (s *BatchDeleteAgentFilesResponseBodyDataResults) GetFailedPaths() []*string {
	return s.FailedPaths
}

func (s *BatchDeleteAgentFilesResponseBodyDataResults) GetPath() *string {
	return s.Path
}

func (s *BatchDeleteAgentFilesResponseBodyDataResults) GetStatus() *string {
	return s.Status
}

func (s *BatchDeleteAgentFilesResponseBodyDataResults) SetCode(v string) *BatchDeleteAgentFilesResponseBodyDataResults {
	s.Code = &v
	return s
}

func (s *BatchDeleteAgentFilesResponseBodyDataResults) SetFailedPaths(v []*string) *BatchDeleteAgentFilesResponseBodyDataResults {
	s.FailedPaths = v
	return s
}

func (s *BatchDeleteAgentFilesResponseBodyDataResults) SetPath(v string) *BatchDeleteAgentFilesResponseBodyDataResults {
	s.Path = &v
	return s
}

func (s *BatchDeleteAgentFilesResponseBodyDataResults) SetStatus(v string) *BatchDeleteAgentFilesResponseBodyDataResults {
	s.Status = &v
	return s
}

func (s *BatchDeleteAgentFilesResponseBodyDataResults) Validate() error {
	return dara.Validate(s)
}

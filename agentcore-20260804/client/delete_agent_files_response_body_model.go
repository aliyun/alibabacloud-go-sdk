// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAgentFilesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteAgentFilesResponseBody
	GetCode() *string
	SetData(v *DeleteAgentFilesResponseBodyData) *DeleteAgentFilesResponseBody
	GetData() *DeleteAgentFilesResponseBodyData
	SetHttpStatusCode(v int32) *DeleteAgentFilesResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteAgentFilesResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteAgentFilesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteAgentFilesResponseBody
	GetSuccess() *bool
}

type DeleteAgentFilesResponseBody struct {
	// The business result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business result of deleting the agent file or directory.
	Data *DeleteAgentFilesResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s DeleteAgentFilesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentFilesResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteAgentFilesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteAgentFilesResponseBody) GetData() *DeleteAgentFilesResponseBodyData {
	return s.Data
}

func (s *DeleteAgentFilesResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteAgentFilesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteAgentFilesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteAgentFilesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteAgentFilesResponseBody) SetCode(v string) *DeleteAgentFilesResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteAgentFilesResponseBody) SetData(v *DeleteAgentFilesResponseBodyData) *DeleteAgentFilesResponseBody {
	s.Data = v
	return s
}

func (s *DeleteAgentFilesResponseBody) SetHttpStatusCode(v int32) *DeleteAgentFilesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteAgentFilesResponseBody) SetMessage(v string) *DeleteAgentFilesResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteAgentFilesResponseBody) SetRequestId(v string) *DeleteAgentFilesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteAgentFilesResponseBody) SetSuccess(v bool) *DeleteAgentFilesResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteAgentFilesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteAgentFilesResponseBodyData struct {
	// The deletion mode. Valid values: DONE: indicates that the deletion is completed. TASK: indicates that the deletion is processed asynchronously.
	//
	// example:
	//
	// DONE
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The list of deletion results returned for each selected item.
	Results []*DeleteAgentFilesResponseBodyDataResults `json:"results,omitempty" xml:"results,omitempty" type:"Repeated"`
	// The overall state of the deletion.
	//
	// example:
	//
	// SUCCEEDED
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// The ID of the asynchronous task. You can call GetAgentFileTask in the same file space to query the progress and results.
	//
	// example:
	//
	// td1
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s DeleteAgentFilesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentFilesResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteAgentFilesResponseBodyData) GetMode() *string {
	return s.Mode
}

func (s *DeleteAgentFilesResponseBodyData) GetResults() []*DeleteAgentFilesResponseBodyDataResults {
	return s.Results
}

func (s *DeleteAgentFilesResponseBodyData) GetState() *string {
	return s.State
}

func (s *DeleteAgentFilesResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *DeleteAgentFilesResponseBodyData) SetMode(v string) *DeleteAgentFilesResponseBodyData {
	s.Mode = &v
	return s
}

func (s *DeleteAgentFilesResponseBodyData) SetResults(v []*DeleteAgentFilesResponseBodyDataResults) *DeleteAgentFilesResponseBodyData {
	s.Results = v
	return s
}

func (s *DeleteAgentFilesResponseBodyData) SetState(v string) *DeleteAgentFilesResponseBodyData {
	s.State = &v
	return s
}

func (s *DeleteAgentFilesResponseBodyData) SetTaskId(v string) *DeleteAgentFilesResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *DeleteAgentFilesResponseBodyData) Validate() error {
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

type DeleteAgentFilesResponseBodyDataResults struct {
	// The business error code returned when the item fails to be deleted.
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

func (s DeleteAgentFilesResponseBodyDataResults) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentFilesResponseBodyDataResults) GoString() string {
	return s.String()
}

func (s *DeleteAgentFilesResponseBodyDataResults) GetCode() *string {
	return s.Code
}

func (s *DeleteAgentFilesResponseBodyDataResults) GetFailedPaths() []*string {
	return s.FailedPaths
}

func (s *DeleteAgentFilesResponseBodyDataResults) GetPath() *string {
	return s.Path
}

func (s *DeleteAgentFilesResponseBodyDataResults) GetStatus() *string {
	return s.Status
}

func (s *DeleteAgentFilesResponseBodyDataResults) SetCode(v string) *DeleteAgentFilesResponseBodyDataResults {
	s.Code = &v
	return s
}

func (s *DeleteAgentFilesResponseBodyDataResults) SetFailedPaths(v []*string) *DeleteAgentFilesResponseBodyDataResults {
	s.FailedPaths = v
	return s
}

func (s *DeleteAgentFilesResponseBodyDataResults) SetPath(v string) *DeleteAgentFilesResponseBodyDataResults {
	s.Path = &v
	return s
}

func (s *DeleteAgentFilesResponseBodyDataResults) SetStatus(v string) *DeleteAgentFilesResponseBodyDataResults {
	s.Status = &v
	return s
}

func (s *DeleteAgentFilesResponseBodyDataResults) Validate() error {
	return dara.Validate(s)
}

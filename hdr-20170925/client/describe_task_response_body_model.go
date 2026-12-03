// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeTaskResponseBody
	GetCode() *string
	SetContent(v string) *DescribeTaskResponseBody
	GetContent() *string
	SetCreatedTime(v int64) *DescribeTaskResponseBody
	GetCreatedTime() *int64
	SetMessage(v string) *DescribeTaskResponseBody
	GetMessage() *string
	SetName(v string) *DescribeTaskResponseBody
	GetName() *string
	SetProgress(v int32) *DescribeTaskResponseBody
	GetProgress() *int32
	SetRequestId(v string) *DescribeTaskResponseBody
	GetRequestId() *string
	SetStatusCode(v string) *DescribeTaskResponseBody
	GetStatusCode() *string
	SetSuccess(v bool) *DescribeTaskResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *DescribeTaskResponseBody
	GetTaskId() *string
	SetUpdatedTime(v int64) *DescribeTaskResponseBody
	GetUpdatedTime() *int64
}

type DescribeTaskResponseBody struct {
	// The return code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The task content.
	//
	// example:
	//
	// {"sitePairId":"s-xxxxxxxxxxxxxxxxxx","serverId":"sr-xxxxxxxxxxxxxxxxxx"}
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 1646100927
	CreatedTime *int64 `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The task name.
	//
	// example:
	//
	// hdr.task.name.TestFailoverTask
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The task progress percentage.
	//
	// example:
	//
	// 100
	Progress *int32 `json:"Progress,omitempty" xml:"Progress,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 8F8A2274-F2A5-5782-89A0-7FA442BFA16B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The task status.
	//
	// example:
	//
	// hdr.task.TestFailoverTask.waitStartFailover
	StatusCode *string `json:"StatusCode,omitempty" xml:"StatusCode,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-000bzkmmlwh57miq4mwh
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The last modification time.
	//
	// example:
	//
	// 1636452195
	UpdatedTime *int64 `json:"UpdatedTime,omitempty" xml:"UpdatedTime,omitempty"`
}

func (s DescribeTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeTaskResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeTaskResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeTaskResponseBody) GetContent() *string {
	return s.Content
}

func (s *DescribeTaskResponseBody) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *DescribeTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeTaskResponseBody) GetName() *string {
	return s.Name
}

func (s *DescribeTaskResponseBody) GetProgress() *int32 {
	return s.Progress
}

func (s *DescribeTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeTaskResponseBody) GetStatusCode() *string {
	return s.StatusCode
}

func (s *DescribeTaskResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeTaskResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeTaskResponseBody) GetUpdatedTime() *int64 {
	return s.UpdatedTime
}

func (s *DescribeTaskResponseBody) SetCode(v string) *DescribeTaskResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeTaskResponseBody) SetContent(v string) *DescribeTaskResponseBody {
	s.Content = &v
	return s
}

func (s *DescribeTaskResponseBody) SetCreatedTime(v int64) *DescribeTaskResponseBody {
	s.CreatedTime = &v
	return s
}

func (s *DescribeTaskResponseBody) SetMessage(v string) *DescribeTaskResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeTaskResponseBody) SetName(v string) *DescribeTaskResponseBody {
	s.Name = &v
	return s
}

func (s *DescribeTaskResponseBody) SetProgress(v int32) *DescribeTaskResponseBody {
	s.Progress = &v
	return s
}

func (s *DescribeTaskResponseBody) SetRequestId(v string) *DescribeTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeTaskResponseBody) SetStatusCode(v string) *DescribeTaskResponseBody {
	s.StatusCode = &v
	return s
}

func (s *DescribeTaskResponseBody) SetSuccess(v bool) *DescribeTaskResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeTaskResponseBody) SetTaskId(v string) *DescribeTaskResponseBody {
	s.TaskId = &v
	return s
}

func (s *DescribeTaskResponseBody) SetUpdatedTime(v int64) *DescribeTaskResponseBody {
	s.UpdatedTime = &v
	return s
}

func (s *DescribeTaskResponseBody) Validate() error {
	return dara.Validate(s)
}

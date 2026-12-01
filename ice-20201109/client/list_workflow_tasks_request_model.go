// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkflowTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndOfCreateTime(v string) *ListWorkflowTasksRequest
	GetEndOfCreateTime() *string
	SetKeyText(v string) *ListWorkflowTasksRequest
	GetKeyText() *string
	SetMaxResults(v int32) *ListWorkflowTasksRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListWorkflowTasksRequest
	GetNextToken() *string
	SetStartOfCreateTime(v string) *ListWorkflowTasksRequest
	GetStartOfCreateTime() *string
	SetWorkflowId(v string) *ListWorkflowTasksRequest
	GetWorkflowId() *string
	SetWorkflowName(v string) *ListWorkflowTasksRequest
	GetWorkflowName() *string
}

type ListWorkflowTasksRequest struct {
	// The end time for the task creation time filter. Only the last 90 days are supported. Specify the time in ISO 8601 format in UTC (ending with Z).
	//
	// example:
	//
	// 2025-07-15T00:00:00Z
	EndOfCreateTime *string `json:"EndOfCreateTime,omitempty" xml:"EndOfCreateTime,omitempty"`
	// The file name or media asset ID. This parameter supports fuzzy match for TaskInput and has a maximum length of 32 characters.
	//
	// example:
	//
	// ******7aa4cc4459ada8ef35f7******
	//
	// or
	//
	// **TestVideo***.flv
	KeyText *string `json:"KeyText,omitempty" xml:"KeyText,omitempty"`
	// The maximum number of media workflow task instances to return. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next page in a continuous paging query. This parameter is not returned for the first page.
	//
	// example:
	//
	// **************VRpbWUQARgBIpcBCgkA1bUtaAAAAAAKiQEDhAAAADFTMzg2NTY2NjU2MzM3NjU2NjYyMzkzMTYyMzI2MjYzNjY2**********
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The start time for the task creation time filter. Only the last 90 days are supported. Specify the time in ISO 8601 format in UTC (ending with Z).
	//
	// example:
	//
	// 2025-07-12T00:00:00Z
	StartOfCreateTime *string `json:"StartOfCreateTime,omitempty" xml:"StartOfCreateTime,omitempty"`
	// The ID of the workflow template. You can view the template ID in the [Intelligent Media Services console](https://ims.console.aliyun.com/settings/workflow/list) by choosing Configuration Management > Workflow Templates.
	//
	// example:
	//
	// ******b4fb044839815d4f2cd8******
	WorkflowId *string `json:"WorkflowId,omitempty" xml:"WorkflowId,omitempty"`
	// The name of the workflow template.
	//
	// example:
	//
	// example-workflow-****
	WorkflowName *string `json:"WorkflowName,omitempty" xml:"WorkflowName,omitempty"`
}

func (s ListWorkflowTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s ListWorkflowTasksRequest) GoString() string {
	return s.String()
}

func (s *ListWorkflowTasksRequest) GetEndOfCreateTime() *string {
	return s.EndOfCreateTime
}

func (s *ListWorkflowTasksRequest) GetKeyText() *string {
	return s.KeyText
}

func (s *ListWorkflowTasksRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListWorkflowTasksRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListWorkflowTasksRequest) GetStartOfCreateTime() *string {
	return s.StartOfCreateTime
}

func (s *ListWorkflowTasksRequest) GetWorkflowId() *string {
	return s.WorkflowId
}

func (s *ListWorkflowTasksRequest) GetWorkflowName() *string {
	return s.WorkflowName
}

func (s *ListWorkflowTasksRequest) SetEndOfCreateTime(v string) *ListWorkflowTasksRequest {
	s.EndOfCreateTime = &v
	return s
}

func (s *ListWorkflowTasksRequest) SetKeyText(v string) *ListWorkflowTasksRequest {
	s.KeyText = &v
	return s
}

func (s *ListWorkflowTasksRequest) SetMaxResults(v int32) *ListWorkflowTasksRequest {
	s.MaxResults = &v
	return s
}

func (s *ListWorkflowTasksRequest) SetNextToken(v string) *ListWorkflowTasksRequest {
	s.NextToken = &v
	return s
}

func (s *ListWorkflowTasksRequest) SetStartOfCreateTime(v string) *ListWorkflowTasksRequest {
	s.StartOfCreateTime = &v
	return s
}

func (s *ListWorkflowTasksRequest) SetWorkflowId(v string) *ListWorkflowTasksRequest {
	s.WorkflowId = &v
	return s
}

func (s *ListWorkflowTasksRequest) SetWorkflowName(v string) *ListWorkflowTasksRequest {
	s.WorkflowName = &v
	return s
}

func (s *ListWorkflowTasksRequest) Validate() error {
	return dara.Validate(s)
}

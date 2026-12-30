// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchEditWorkspaceQueuesReceipt interface {
	dara.Model
	String() string
	GoString() string
	SetAcceptedQueues(v []*string) *BatchEditWorkspaceQueuesReceipt
	GetAcceptedQueues() []*string
	SetSkippedQueues(v []*string) *BatchEditWorkspaceQueuesReceipt
	GetSkippedQueues() []*string
	SetWorkflowInstanceId(v int64) *BatchEditWorkspaceQueuesReceipt
	GetWorkflowInstanceId() *int64
	SetWorkspaceId(v string) *BatchEditWorkspaceQueuesReceipt
	GetWorkspaceId() *string
}

type BatchEditWorkspaceQueuesReceipt struct {
	// 这些队列的目标形态会在工作流里被逐步写下去。
	AcceptedQueues []*string `json:"acceptedQueues,omitempty" xml:"acceptedQueues,omitempty" type:"Repeated"`
	// 现值已经等于目标值，无需任何写入。
	SkippedQueues []*string `json:"skippedQueues,omitempty" xml:"skippedQueues,omitempty" type:"Repeated"`
	// 为 null 表示本次请求的全部队列都已经是目标形态，没有起工作流（幂等 no-op）。
	//
	// example:
	//
	// 9527
	WorkflowInstanceId *int64 `json:"workflowInstanceId,omitempty" xml:"workflowInstanceId,omitempty"`
	// 工作空间id。
	//
	// example:
	//
	// w-1234abcd
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s BatchEditWorkspaceQueuesReceipt) String() string {
	return dara.Prettify(s)
}

func (s BatchEditWorkspaceQueuesReceipt) GoString() string {
	return s.String()
}

func (s *BatchEditWorkspaceQueuesReceipt) GetAcceptedQueues() []*string {
	return s.AcceptedQueues
}

func (s *BatchEditWorkspaceQueuesReceipt) GetSkippedQueues() []*string {
	return s.SkippedQueues
}

func (s *BatchEditWorkspaceQueuesReceipt) GetWorkflowInstanceId() *int64 {
	return s.WorkflowInstanceId
}

func (s *BatchEditWorkspaceQueuesReceipt) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *BatchEditWorkspaceQueuesReceipt) SetAcceptedQueues(v []*string) *BatchEditWorkspaceQueuesReceipt {
	s.AcceptedQueues = v
	return s
}

func (s *BatchEditWorkspaceQueuesReceipt) SetSkippedQueues(v []*string) *BatchEditWorkspaceQueuesReceipt {
	s.SkippedQueues = v
	return s
}

func (s *BatchEditWorkspaceQueuesReceipt) SetWorkflowInstanceId(v int64) *BatchEditWorkspaceQueuesReceipt {
	s.WorkflowInstanceId = &v
	return s
}

func (s *BatchEditWorkspaceQueuesReceipt) SetWorkspaceId(v string) *BatchEditWorkspaceQueuesReceipt {
	s.WorkspaceId = &v
	return s
}

func (s *BatchEditWorkspaceQueuesReceipt) Validate() error {
	return dara.Validate(s)
}

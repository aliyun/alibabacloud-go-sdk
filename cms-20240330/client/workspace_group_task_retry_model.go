// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iWorkspaceGroupTaskRetry interface {
	dara.Model
	String() string
	GoString() string
	SetAccepted(v bool) *WorkspaceGroupTaskRetry
	GetAccepted() *bool
	SetRetryAt(v string) *WorkspaceGroupTaskRetry
	GetRetryAt() *string
	SetTaskId(v string) *WorkspaceGroupTaskRetry
	GetTaskId() *string
}

type WorkspaceGroupTaskRetry struct {
	// true 表示已提前退避时间或已经到期；仍由 worker 正常认领执行。
	Accepted *bool `json:"accepted,omitempty" xml:"accepted,omitempty"`
	// 数据库记录的 UTC ISO 8601 最早可重试时间。
	RetryAt *string `json:"retryAt,omitempty" xml:"retryAt,omitempty"`
	// 被安排重试的当前任务 UUID。
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
}

func (s WorkspaceGroupTaskRetry) String() string {
	return dara.Prettify(s)
}

func (s WorkspaceGroupTaskRetry) GoString() string {
	return s.String()
}

func (s *WorkspaceGroupTaskRetry) GetAccepted() *bool {
	return s.Accepted
}

func (s *WorkspaceGroupTaskRetry) GetRetryAt() *string {
	return s.RetryAt
}

func (s *WorkspaceGroupTaskRetry) GetTaskId() *string {
	return s.TaskId
}

func (s *WorkspaceGroupTaskRetry) SetAccepted(v bool) *WorkspaceGroupTaskRetry {
	s.Accepted = &v
	return s
}

func (s *WorkspaceGroupTaskRetry) SetRetryAt(v string) *WorkspaceGroupTaskRetry {
	s.RetryAt = &v
	return s
}

func (s *WorkspaceGroupTaskRetry) SetTaskId(v string) *WorkspaceGroupTaskRetry {
	s.TaskId = &v
	return s
}

func (s *WorkspaceGroupTaskRetry) Validate() error {
	return dara.Validate(s)
}

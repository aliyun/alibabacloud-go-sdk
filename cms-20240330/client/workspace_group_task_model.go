// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iWorkspaceGroupTask interface {
	dara.Model
	String() string
	GoString() string
	SetAttempts(v int32) *WorkspaceGroupTask
	GetAttempts() *int32
	SetCreatedAt(v string) *WorkspaceGroupTask
	GetCreatedAt() *string
	SetErrorType(v string) *WorkspaceGroupTask
	GetErrorType() *string
	SetPhase(v string) *WorkspaceGroupTask
	GetPhase() *string
	SetProcessedCount(v int64) *WorkspaceGroupTask
	GetProcessedCount() *int64
	SetRetryAt(v string) *WorkspaceGroupTask
	GetRetryAt() *string
	SetSupersededBy(v string) *WorkspaceGroupTask
	GetSupersededBy() *string
	SetTargetVersion(v int64) *WorkspaceGroupTask
	GetTargetVersion() *int64
	SetTaskId(v string) *WorkspaceGroupTask
	GetTaskId() *string
	SetUpdatedAt(v string) *WorkspaceGroupTask
	GetUpdatedAt() *string
}

type WorkspaceGroupTask struct {
	// 已经认领执行的次数。
	Attempts *int32 `json:"attempts,omitempty" xml:"attempts,omitempty"`
	// UTC ISO 8601 时间。
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// 安全的错误分类，不包含凭证或原始云端错误。
	ErrorType *string `json:"errorType,omitempty" xml:"errorType,omitempty"`
	// PENDING、COMPILING、PUBLISHING、WAITING_ACTIVATION、SCANNING、VERIFYING、MEMBERSHIP_SUCCEEDED 或 SUPERSEDED；排队不表示已打标。
	Phase *string `json:"phase,omitempty" xml:"phase,omitempty"`
	// 已保存检查点对应的处理数量；不是精确百分比。
	ProcessedCount *int64 `json:"processedCount,omitempty" xml:"processedCount,omitempty"`
	// UTC ISO 8601 时间；为空表示没有安排延迟重试。
	RetryAt *string `json:"retryAt,omitempty" xml:"retryAt,omitempty"`
	// 本任务被新版本替代后的任务 UUID。
	SupersededBy *string `json:"supersededBy,omitempty" xml:"supersededBy,omitempty"`
	// 本任务期望执行的规则版本。
	TargetVersion *int64 `json:"targetVersion,omitempty" xml:"targetVersion,omitempty"`
	// 持久化任务 UUID。
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// UTC ISO 8601 时间。
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s WorkspaceGroupTask) String() string {
	return dara.Prettify(s)
}

func (s WorkspaceGroupTask) GoString() string {
	return s.String()
}

func (s *WorkspaceGroupTask) GetAttempts() *int32 {
	return s.Attempts
}

func (s *WorkspaceGroupTask) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *WorkspaceGroupTask) GetErrorType() *string {
	return s.ErrorType
}

func (s *WorkspaceGroupTask) GetPhase() *string {
	return s.Phase
}

func (s *WorkspaceGroupTask) GetProcessedCount() *int64 {
	return s.ProcessedCount
}

func (s *WorkspaceGroupTask) GetRetryAt() *string {
	return s.RetryAt
}

func (s *WorkspaceGroupTask) GetSupersededBy() *string {
	return s.SupersededBy
}

func (s *WorkspaceGroupTask) GetTargetVersion() *int64 {
	return s.TargetVersion
}

func (s *WorkspaceGroupTask) GetTaskId() *string {
	return s.TaskId
}

func (s *WorkspaceGroupTask) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *WorkspaceGroupTask) SetAttempts(v int32) *WorkspaceGroupTask {
	s.Attempts = &v
	return s
}

func (s *WorkspaceGroupTask) SetCreatedAt(v string) *WorkspaceGroupTask {
	s.CreatedAt = &v
	return s
}

func (s *WorkspaceGroupTask) SetErrorType(v string) *WorkspaceGroupTask {
	s.ErrorType = &v
	return s
}

func (s *WorkspaceGroupTask) SetPhase(v string) *WorkspaceGroupTask {
	s.Phase = &v
	return s
}

func (s *WorkspaceGroupTask) SetProcessedCount(v int64) *WorkspaceGroupTask {
	s.ProcessedCount = &v
	return s
}

func (s *WorkspaceGroupTask) SetRetryAt(v string) *WorkspaceGroupTask {
	s.RetryAt = &v
	return s
}

func (s *WorkspaceGroupTask) SetSupersededBy(v string) *WorkspaceGroupTask {
	s.SupersededBy = &v
	return s
}

func (s *WorkspaceGroupTask) SetTargetVersion(v int64) *WorkspaceGroupTask {
	s.TargetVersion = &v
	return s
}

func (s *WorkspaceGroupTask) SetTaskId(v string) *WorkspaceGroupTask {
	s.TaskId = &v
	return s
}

func (s *WorkspaceGroupTask) SetUpdatedAt(v string) *WorkspaceGroupTask {
	s.UpdatedAt = &v
	return s
}

func (s *WorkspaceGroupTask) Validate() error {
	return dara.Validate(s)
}

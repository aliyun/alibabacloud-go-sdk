// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iWorkspaceGroupMetricSchedule interface {
	dara.Model
	String() string
	GoString() string
	SetAttempts(v int32) *WorkspaceGroupMetricSchedule
	GetAttempts() *int32
	SetDesiredVersion(v int64) *WorkspaceGroupMetricSchedule
	GetDesiredVersion() *int64
	SetErrorType(v string) *WorkspaceGroupMetricSchedule
	GetErrorType() *string
	SetLastRoundFinishedAt(v string) *WorkspaceGroupMetricSchedule
	GetLastRoundFinishedAt() *string
	SetNextDueAt(v string) *WorkspaceGroupMetricSchedule
	GetNextDueAt() *string
	SetProcessedCount(v int64) *WorkspaceGroupMetricSchedule
	GetProcessedCount() *int64
	SetRoundVersion(v int64) *WorkspaceGroupMetricSchedule
	GetRoundVersion() *int64
	SetUpdatedAt(v string) *WorkspaceGroupMetricSchedule
	GetUpdatedAt() *string
}

type WorkspaceGroupMetricSchedule struct {
	// 当前轮次的认领次数。
	Attempts *int32 `json:"attempts,omitempty" xml:"attempts,omitempty"`
	// 最近一次指标配置或成员完成通知版本。
	DesiredVersion *int64 `json:"desiredVersion,omitempty" xml:"desiredVersion,omitempty"`
	// 安全的错误分类，不含原始异常。
	ErrorType *string `json:"errorType,omitempty" xml:"errorType,omitempty"`
	// UTC ISO 8601 时间；不代表目标发送成功。
	LastRoundFinishedAt *string `json:"lastRoundFinishedAt,omitempty" xml:"lastRoundFinishedAt,omitempty"`
	// UTC ISO 8601 时间；为空表示未安排周期执行。
	NextDueAt *string `json:"nextDueAt,omitempty" xml:"nextDueAt,omitempty"`
	// 已保存的处理计数，不是精确进度百分比。
	ProcessedCount *int64 `json:"processedCount,omitempty" xml:"processedCount,omitempty"`
	// 当前调度轮次消费的通知版本。
	RoundVersion *int64 `json:"roundVersion,omitempty" xml:"roundVersion,omitempty"`
	// UTC ISO 8601 时间。
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s WorkspaceGroupMetricSchedule) String() string {
	return dara.Prettify(s)
}

func (s WorkspaceGroupMetricSchedule) GoString() string {
	return s.String()
}

func (s *WorkspaceGroupMetricSchedule) GetAttempts() *int32 {
	return s.Attempts
}

func (s *WorkspaceGroupMetricSchedule) GetDesiredVersion() *int64 {
	return s.DesiredVersion
}

func (s *WorkspaceGroupMetricSchedule) GetErrorType() *string {
	return s.ErrorType
}

func (s *WorkspaceGroupMetricSchedule) GetLastRoundFinishedAt() *string {
	return s.LastRoundFinishedAt
}

func (s *WorkspaceGroupMetricSchedule) GetNextDueAt() *string {
	return s.NextDueAt
}

func (s *WorkspaceGroupMetricSchedule) GetProcessedCount() *int64 {
	return s.ProcessedCount
}

func (s *WorkspaceGroupMetricSchedule) GetRoundVersion() *int64 {
	return s.RoundVersion
}

func (s *WorkspaceGroupMetricSchedule) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *WorkspaceGroupMetricSchedule) SetAttempts(v int32) *WorkspaceGroupMetricSchedule {
	s.Attempts = &v
	return s
}

func (s *WorkspaceGroupMetricSchedule) SetDesiredVersion(v int64) *WorkspaceGroupMetricSchedule {
	s.DesiredVersion = &v
	return s
}

func (s *WorkspaceGroupMetricSchedule) SetErrorType(v string) *WorkspaceGroupMetricSchedule {
	s.ErrorType = &v
	return s
}

func (s *WorkspaceGroupMetricSchedule) SetLastRoundFinishedAt(v string) *WorkspaceGroupMetricSchedule {
	s.LastRoundFinishedAt = &v
	return s
}

func (s *WorkspaceGroupMetricSchedule) SetNextDueAt(v string) *WorkspaceGroupMetricSchedule {
	s.NextDueAt = &v
	return s
}

func (s *WorkspaceGroupMetricSchedule) SetProcessedCount(v int64) *WorkspaceGroupMetricSchedule {
	s.ProcessedCount = &v
	return s
}

func (s *WorkspaceGroupMetricSchedule) SetRoundVersion(v int64) *WorkspaceGroupMetricSchedule {
	s.RoundVersion = &v
	return s
}

func (s *WorkspaceGroupMetricSchedule) SetUpdatedAt(v string) *WorkspaceGroupMetricSchedule {
	s.UpdatedAt = &v
	return s
}

func (s *WorkspaceGroupMetricSchedule) Validate() error {
	return dara.Validate(s)
}

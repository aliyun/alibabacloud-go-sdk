// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictDetection interface {
	dara.Model
	String() string
	GoString() string
	SetCompletedAt(v string) *AlertTargetConflictDetection
	GetCompletedAt() *string
	SetDetectionId(v string) *AlertTargetConflictDetection
	GetDetectionId() *string
	SetEvaluatedCount(v int64) *AlertTargetConflictDetection
	GetEvaluatedCount() *int64
	SetFailure(v *AlertTargetConflictFailure) *AlertTargetConflictDetection
	GetFailure() *AlertTargetConflictFailure
	SetPhase(v string) *AlertTargetConflictDetection
	GetPhase() *string
	SetProcessedRows(v int64) *AlertTargetConflictDetection
	GetProcessedRows() *int64
	SetQueuedAt(v string) *AlertTargetConflictDetection
	GetQueuedAt() *string
	SetReadCompletedAt(v string) *AlertTargetConflictDetection
	GetReadCompletedAt() *string
	SetReadStartedAt(v string) *AlertTargetConflictDetection
	GetReadStartedAt() *string
	SetStartedAt(v string) *AlertTargetConflictDetection
	GetStartedAt() *string
	SetState(v string) *AlertTargetConflictDetection
	GetState() *string
}

type AlertTargetConflictDetection struct {
	// ISO 8601 格式，包含时区；检测成功或失败的结束时间，运行中为空。
	CompletedAt *string `json:"completedAt,omitempty" xml:"completedAt,omitempty"`
	// 最近一次检测的不透明标识，不是查询任意历史任务的凭据。
	DetectionId *string `json:"detectionId,omitempty" xml:"detectionId,omitempty"`
	// 允许同一身份被重复评估，不等于最终去重对象数。
	EvaluatedCount *int64 `json:"evaluatedCount,omitempty" xml:"evaluatedCount,omitempty"`
	// 失败时返回安全码和通用说明；不包含 SQL、原始配置、凭证或解析 cause，其他状态可为空。
	//
	// if can be null:
	// true
	Failure *AlertTargetConflictFailure `json:"failure,omitempty" xml:"failure,omitempty"`
	// READ_AND_COMPARE：读取与比较；FINALIZE：冻结结果并汇总；PUBLISH：原子发布。排队时可为空。
	Phase *string `json:"phase,omitempty" xml:"phase,omitempty"`
	// 进度计数，不是独立对象总量，不用于计算精确百分比。
	ProcessedRows *int64 `json:"processedRows,omitempty" xml:"processedRows,omitempty"`
	// ISO 8601 格式，包含时区；表示持久接纳时间，不表示已开始读取。
	QueuedAt *string `json:"queuedAt,omitempty" xml:"queuedAt,omitempty"`
	// ISO 8601 格式，包含时区；读取未完成时为空。
	ReadCompletedAt *string `json:"readCompletedAt,omitempty" xml:"readCompletedAt,omitempty"`
	// ISO 8601 格式，包含时区；不是整户一致性快照时间。
	ReadStartedAt *string `json:"readStartedAt,omitempty" xml:"readStartedAt,omitempty"`
	// ISO 8601 格式，包含时区；尚未开始时为空。
	StartedAt *string `json:"startedAt,omitempty" xml:"startedAt,omitempty"`
	// QUEUED：已持久接纳；RUNNING：检测中；SUCCESS：完整检测并发布成功，不表示无冲突；FAILED：检测失败，上次成功结果保持不变。
	State *string `json:"state,omitempty" xml:"state,omitempty"`
}

func (s AlertTargetConflictDetection) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictDetection) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictDetection) GetCompletedAt() *string {
	return s.CompletedAt
}

func (s *AlertTargetConflictDetection) GetDetectionId() *string {
	return s.DetectionId
}

func (s *AlertTargetConflictDetection) GetEvaluatedCount() *int64 {
	return s.EvaluatedCount
}

func (s *AlertTargetConflictDetection) GetFailure() *AlertTargetConflictFailure {
	return s.Failure
}

func (s *AlertTargetConflictDetection) GetPhase() *string {
	return s.Phase
}

func (s *AlertTargetConflictDetection) GetProcessedRows() *int64 {
	return s.ProcessedRows
}

func (s *AlertTargetConflictDetection) GetQueuedAt() *string {
	return s.QueuedAt
}

func (s *AlertTargetConflictDetection) GetReadCompletedAt() *string {
	return s.ReadCompletedAt
}

func (s *AlertTargetConflictDetection) GetReadStartedAt() *string {
	return s.ReadStartedAt
}

func (s *AlertTargetConflictDetection) GetStartedAt() *string {
	return s.StartedAt
}

func (s *AlertTargetConflictDetection) GetState() *string {
	return s.State
}

func (s *AlertTargetConflictDetection) SetCompletedAt(v string) *AlertTargetConflictDetection {
	s.CompletedAt = &v
	return s
}

func (s *AlertTargetConflictDetection) SetDetectionId(v string) *AlertTargetConflictDetection {
	s.DetectionId = &v
	return s
}

func (s *AlertTargetConflictDetection) SetEvaluatedCount(v int64) *AlertTargetConflictDetection {
	s.EvaluatedCount = &v
	return s
}

func (s *AlertTargetConflictDetection) SetFailure(v *AlertTargetConflictFailure) *AlertTargetConflictDetection {
	s.Failure = v
	return s
}

func (s *AlertTargetConflictDetection) SetPhase(v string) *AlertTargetConflictDetection {
	s.Phase = &v
	return s
}

func (s *AlertTargetConflictDetection) SetProcessedRows(v int64) *AlertTargetConflictDetection {
	s.ProcessedRows = &v
	return s
}

func (s *AlertTargetConflictDetection) SetQueuedAt(v string) *AlertTargetConflictDetection {
	s.QueuedAt = &v
	return s
}

func (s *AlertTargetConflictDetection) SetReadCompletedAt(v string) *AlertTargetConflictDetection {
	s.ReadCompletedAt = &v
	return s
}

func (s *AlertTargetConflictDetection) SetReadStartedAt(v string) *AlertTargetConflictDetection {
	s.ReadStartedAt = &v
	return s
}

func (s *AlertTargetConflictDetection) SetStartedAt(v string) *AlertTargetConflictDetection {
	s.StartedAt = &v
	return s
}

func (s *AlertTargetConflictDetection) SetState(v string) *AlertTargetConflictDetection {
	s.State = &v
	return s
}

func (s *AlertTargetConflictDetection) Validate() error {
	if s.Failure != nil {
		if err := s.Failure.Validate(); err != nil {
			return err
		}
	}
	return nil
}

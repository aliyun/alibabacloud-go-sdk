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
	// The time when the detection succeeded or failed, in ISO 8601 format with time zone. This field is empty while the detection is running.
	//
	// example:
	//
	// 2026-11-17T17:02:07+08:00
	CompletedAt *string `json:"completedAt,omitempty" xml:"completedAt,omitempty"`
	// The opaque identifier of the most recent detection. This is not a credential for querying arbitrary historical tasks.
	//
	// example:
	//
	// det-20261117-0001
	DetectionId *string `json:"detectionId,omitempty" xml:"detectionId,omitempty"`
	// The number of evaluations. The same identity can be evaluated multiple times, so this value does not equal the final number of deduplicated objects.
	//
	// example:
	//
	// 256
	EvaluatedCount *int64 `json:"evaluatedCount,omitempty" xml:"evaluatedCount,omitempty"`
	// The sanitized failure description. When a failure occurs, a security code and a general description are returned. This does not include SQL statements, raw configurations, credentials, or parsed causes. This field can be empty for other states.
	//
	// if can be null:
	// true
	Failure *AlertTargetConflictFailure `json:"failure,omitempty" xml:"failure,omitempty"`
	// The detection phase. Valid values:
	//
	// - READ_AND_COMPARE: Read and compare.
	//
	// - FINALIZE: Freeze results and summarize.
	//
	// - PUBLISH: Atomic publishing.
	//
	// This field can be empty when the detection is queued.
	//
	// example:
	//
	// PUBLISH
	Phase *string `json:"phase,omitempty" xml:"phase,omitempty"`
	// The progress count of processed source rows. This is not the total number of independent objects and cannot be used to calculate an exact percentage.
	//
	// example:
	//
	// 128
	ProcessedRows *int64 `json:"processedRows,omitempty" xml:"processedRows,omitempty"`
	// The time when the detection was persistently accepted, in ISO 8601 format with time zone. This does not indicate that reading has started.
	//
	// example:
	//
	// 2026-11-17T17:00:02+08:00
	QueuedAt *string `json:"queuedAt,omitempty" xml:"queuedAt,omitempty"`
	// The time when reading was completed, in ISO 8601 format with time zone. This field is empty if reading is not completed.
	//
	// example:
	//
	// 2026-11-17T17:02:07+08:00
	ReadCompletedAt *string `json:"readCompletedAt,omitempty" xml:"readCompletedAt,omitempty"`
	// The time when reading started, in ISO 8601 format with time zone. This is not the account-wide consistency snapshot time.
	//
	// example:
	//
	// 2026-11-17T17:00:02+08:00
	ReadStartedAt *string `json:"readStartedAt,omitempty" xml:"readStartedAt,omitempty"`
	// The time when the detection started, in ISO 8601 format with time zone. This field is empty if the detection has not started.
	//
	// example:
	//
	// 2026-11-17T17:00:02+08:00
	StartedAt *string `json:"startedAt,omitempty" xml:"startedAt,omitempty"`
	// The detection status. Valid values:
	//
	// - QUEUED: Persistently accepted.
	//
	// - RUNNING: Detection in progress.
	//
	// - SUCCESS: Full detection and successful publishing. This does not indicate the absence of conflicts.
	//
	// - FAILED: Detection failed. The previous successful result remains unchanged.
	//
	// example:
	//
	// SUCCESS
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

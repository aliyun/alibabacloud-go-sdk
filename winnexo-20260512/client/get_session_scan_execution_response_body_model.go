// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionScanExecutionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAnalysisType(v string) *GetSessionScanExecutionResponseBody
	GetAnalysisType() *string
	SetBlockedReason(v string) *GetSessionScanExecutionResponseBody
	GetBlockedReason() *string
	SetCanContinue(v bool) *GetSessionScanExecutionResponseBody
	GetCanContinue() *bool
	SetCode(v string) *GetSessionScanExecutionResponseBody
	GetCode() *string
	SetCountUnit(v string) *GetSessionScanExecutionResponseBody
	GetCountUnit() *string
	SetCreatedAt(v string) *GetSessionScanExecutionResponseBody
	GetCreatedAt() *string
	SetDefinitionId(v string) *GetSessionScanExecutionResponseBody
	GetDefinitionId() *string
	SetDefinitionVersion(v int32) *GetSessionScanExecutionResponseBody
	GetDefinitionVersion() *int32
	SetDispatchStatus(v string) *GetSessionScanExecutionResponseBody
	GetDispatchStatus() *string
	SetEndedAt(v string) *GetSessionScanExecutionResponseBody
	GetEndedAt() *string
	SetExecutionMode(v string) *GetSessionScanExecutionResponseBody
	GetExecutionMode() *string
	SetFailureReason(v string) *GetSessionScanExecutionResponseBody
	GetFailureReason() *string
	SetMessage(v string) *GetSessionScanExecutionResponseBody
	GetMessage() *string
	SetName(v string) *GetSessionScanExecutionResponseBody
	GetName() *string
	SetProgressPhase(v string) *GetSessionScanExecutionResponseBody
	GetProgressPhase() *string
	SetRequestId(v string) *GetSessionScanExecutionResponseBody
	GetRequestId() *string
	SetResultType(v string) *GetSessionScanExecutionResponseBody
	GetResultType() *string
	SetScanNotice(v string) *GetSessionScanExecutionResponseBody
	GetScanNotice() *string
	SetScannedCount(v int32) *GetSessionScanExecutionResponseBody
	GetScannedCount() *int32
	SetScenario(v string) *GetSessionScanExecutionResponseBody
	GetScenario() *string
	SetStartedAt(v string) *GetSessionScanExecutionResponseBody
	GetStartedAt() *string
	SetStatus(v string) *GetSessionScanExecutionResponseBody
	GetStatus() *string
	SetTaskKey(v string) *GetSessionScanExecutionResponseBody
	GetTaskKey() *string
	SetTotalCount(v int32) *GetSessionScanExecutionResponseBody
	GetTotalCount() *int32
	SetTriggerType(v string) *GetSessionScanExecutionResponseBody
	GetTriggerType() *string
	SetWindowEnd(v string) *GetSessionScanExecutionResponseBody
	GetWindowEnd() *string
	SetWindowStart(v string) *GetSessionScanExecutionResponseBody
	GetWindowStart() *string
}

type GetSessionScanExecutionResponseBody struct {
	// The analysis type. Valid values: SEMANTIC (semantic optimization) and CUSTOM_ANALYSIS (custom analysis).
	//
	// example:
	//
	// CUSTOM_ANALYSIS
	AnalysisType *string `json:"analysisType,omitempty" xml:"analysisType,omitempty"`
	// The identifier of the reason why the operation cannot be executed. This parameter is empty if the operation can be executed.
	//
	// example:
	//
	// ANALYSIS_RESULT_NOT_READY
	BlockedReason *string `json:"blockedReason,omitempty" xml:"blockedReason,omitempty"`
	// Specifies whether the current execution allows a new round of follow-up questions. This value is always false for semantic optimization.
	//
	// example:
	//
	// true
	CanContinue *bool `json:"canContinue,omitempty" xml:"canContinue,omitempty"`
	// The business status code. A value of 200 indicates success. A backend error code such as ERR.	- or InvalidParameter.	- indicates failure.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The count unit. Valid values: TURN (Q&A turn) and CONVERSATION (conversation).
	//
	// example:
	//
	// TURN
	CountUnit *string `json:"countUnit,omitempty" xml:"countUnit,omitempty"`
	// The time when the record was created. The time is displayed in UTC.
	//
	// example:
	//
	// 2026-12-14T01:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The task definition ID, which is returned by the create operation or the task list. The value is a positive integer in text format.
	//
	// example:
	//
	// 1024
	DefinitionId *string `json:"definitionId,omitempty" xml:"definitionId,omitempty"`
	// The task definition version used for the current execution.
	//
	// example:
	//
	// 1
	DefinitionVersion *int32 `json:"definitionVersion,omitempty" xml:"definitionVersion,omitempty"`
	// The scheduling and delivery status. The status changes asynchronously after the request is accepted.
	//
	// example:
	//
	// SUBMITTED
	DispatchStatus *string `json:"dispatchStatus,omitempty" xml:"dispatchStatus,omitempty"`
	// The execution end time. The time is displayed in UTC. This parameter is empty if the execution has not ended.
	//
	// example:
	//
	// 2026-12-14T01:01:00Z
	EndedAt *string `json:"endedAt,omitempty" xml:"endedAt,omitempty"`
	// The execution mode. Valid values: MANUAL (manual) and SCHEDULED (scheduled).
	//
	// example:
	//
	// MANUAL
	ExecutionMode *string `json:"executionMode,omitempty" xml:"executionMode,omitempty"`
	// The public failure reason. This parameter is empty if the execution is successful.
	//
	// example:
	//
	// Analysis materials are unavailable
	FailureReason *string `json:"failureReason,omitempty" xml:"failureReason,omitempty"`
	// The error description. This parameter is empty if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The task name. The name must be 1 to 30 characters in length after leading and trailing spaces are removed.
	//
	// example:
	//
	// Weekly feedback analysis
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The current processing phase of the scan.
	//
	// example:
	//
	// ANALYSIS
	ProgressPhase *string `json:"progressPhase,omitempty" xml:"progressPhase,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The artifact type. Valid values: NONE (no artifact), SEMANTIC_SUGGESTIONS (suggestions), and ANALYSIS_CONVERSATION (analysis conversation).
	//
	// example:
	//
	// ANALYSIS_CONVERSATION
	ResultType *string `json:"resultType,omitempty" xml:"resultType,omitempty"`
	// The description of the scan coverage and skipped records.
	//
	// example:
	//
	// Skipped 1 unassociated Q&A turn
	ScanNotice *string `json:"scanNotice,omitempty" xml:"scanNotice,omitempty"`
	// The number of scanned records. For the unit, see countUnit.
	//
	// example:
	//
	// 20
	ScannedCount *int32 `json:"scannedCount,omitempty" xml:"scannedCount,omitempty"`
	// The analysis scenario. Valid values: GENERAL (general analysis, default), FEEDBACK (upvote and downvote analysis), and CREDIT (actual deduction analysis).
	//
	// example:
	//
	// FEEDBACK
	Scenario *string `json:"scenario,omitempty" xml:"scenario,omitempty"`
	// The actual start time. The time is displayed in UTC. This parameter is empty if the execution has not started.
	//
	// example:
	//
	// 2026-12-14T01:00:01Z
	StartedAt *string `json:"startedAt,omitempty" xml:"startedAt,omitempty"`
	// The scan status. Valid values: QUEUED (queued), RUNNING (running), SUCCESS (successful), FAILED (failed), and CANCELLED (canceled).
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The execution ID of a scan, which is returned by the run operation or the execution record list.
	//
	// example:
	//
	// SCAN-20261214-0123456789ab
	TaskKey *string `json:"taskKey,omitempty" xml:"taskKey,omitempty"`
	// The target number of records for the current scan. This parameter is empty if the number is unknown.
	//
	// example:
	//
	// 20
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
	// The trigger source of the current execution.
	//
	// example:
	//
	// MANUAL_START
	TriggerType *string `json:"triggerType,omitempty" xml:"triggerType,omitempty"`
	// The end time of the current scan window, exclusive. The time is displayed in UTC.
	//
	// example:
	//
	// 2026-12-13T00:00:00Z
	WindowEnd *string `json:"windowEnd,omitempty" xml:"windowEnd,omitempty"`
	// The start time of the current scan window, inclusive. The time is displayed in UTC.
	//
	// example:
	//
	// 2026-12-12T00:00:00Z
	WindowStart *string `json:"windowStart,omitempty" xml:"windowStart,omitempty"`
}

func (s GetSessionScanExecutionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanExecutionResponseBody) GoString() string {
	return s.String()
}

func (s *GetSessionScanExecutionResponseBody) GetAnalysisType() *string {
	return s.AnalysisType
}

func (s *GetSessionScanExecutionResponseBody) GetBlockedReason() *string {
	return s.BlockedReason
}

func (s *GetSessionScanExecutionResponseBody) GetCanContinue() *bool {
	return s.CanContinue
}

func (s *GetSessionScanExecutionResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetSessionScanExecutionResponseBody) GetCountUnit() *string {
	return s.CountUnit
}

func (s *GetSessionScanExecutionResponseBody) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetSessionScanExecutionResponseBody) GetDefinitionId() *string {
	return s.DefinitionId
}

func (s *GetSessionScanExecutionResponseBody) GetDefinitionVersion() *int32 {
	return s.DefinitionVersion
}

func (s *GetSessionScanExecutionResponseBody) GetDispatchStatus() *string {
	return s.DispatchStatus
}

func (s *GetSessionScanExecutionResponseBody) GetEndedAt() *string {
	return s.EndedAt
}

func (s *GetSessionScanExecutionResponseBody) GetExecutionMode() *string {
	return s.ExecutionMode
}

func (s *GetSessionScanExecutionResponseBody) GetFailureReason() *string {
	return s.FailureReason
}

func (s *GetSessionScanExecutionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetSessionScanExecutionResponseBody) GetName() *string {
	return s.Name
}

func (s *GetSessionScanExecutionResponseBody) GetProgressPhase() *string {
	return s.ProgressPhase
}

func (s *GetSessionScanExecutionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSessionScanExecutionResponseBody) GetResultType() *string {
	return s.ResultType
}

func (s *GetSessionScanExecutionResponseBody) GetScanNotice() *string {
	return s.ScanNotice
}

func (s *GetSessionScanExecutionResponseBody) GetScannedCount() *int32 {
	return s.ScannedCount
}

func (s *GetSessionScanExecutionResponseBody) GetScenario() *string {
	return s.Scenario
}

func (s *GetSessionScanExecutionResponseBody) GetStartedAt() *string {
	return s.StartedAt
}

func (s *GetSessionScanExecutionResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetSessionScanExecutionResponseBody) GetTaskKey() *string {
	return s.TaskKey
}

func (s *GetSessionScanExecutionResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *GetSessionScanExecutionResponseBody) GetTriggerType() *string {
	return s.TriggerType
}

func (s *GetSessionScanExecutionResponseBody) GetWindowEnd() *string {
	return s.WindowEnd
}

func (s *GetSessionScanExecutionResponseBody) GetWindowStart() *string {
	return s.WindowStart
}

func (s *GetSessionScanExecutionResponseBody) SetAnalysisType(v string) *GetSessionScanExecutionResponseBody {
	s.AnalysisType = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetBlockedReason(v string) *GetSessionScanExecutionResponseBody {
	s.BlockedReason = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetCanContinue(v bool) *GetSessionScanExecutionResponseBody {
	s.CanContinue = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetCode(v string) *GetSessionScanExecutionResponseBody {
	s.Code = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetCountUnit(v string) *GetSessionScanExecutionResponseBody {
	s.CountUnit = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetCreatedAt(v string) *GetSessionScanExecutionResponseBody {
	s.CreatedAt = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetDefinitionId(v string) *GetSessionScanExecutionResponseBody {
	s.DefinitionId = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetDefinitionVersion(v int32) *GetSessionScanExecutionResponseBody {
	s.DefinitionVersion = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetDispatchStatus(v string) *GetSessionScanExecutionResponseBody {
	s.DispatchStatus = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetEndedAt(v string) *GetSessionScanExecutionResponseBody {
	s.EndedAt = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetExecutionMode(v string) *GetSessionScanExecutionResponseBody {
	s.ExecutionMode = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetFailureReason(v string) *GetSessionScanExecutionResponseBody {
	s.FailureReason = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetMessage(v string) *GetSessionScanExecutionResponseBody {
	s.Message = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetName(v string) *GetSessionScanExecutionResponseBody {
	s.Name = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetProgressPhase(v string) *GetSessionScanExecutionResponseBody {
	s.ProgressPhase = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetRequestId(v string) *GetSessionScanExecutionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetResultType(v string) *GetSessionScanExecutionResponseBody {
	s.ResultType = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetScanNotice(v string) *GetSessionScanExecutionResponseBody {
	s.ScanNotice = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetScannedCount(v int32) *GetSessionScanExecutionResponseBody {
	s.ScannedCount = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetScenario(v string) *GetSessionScanExecutionResponseBody {
	s.Scenario = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetStartedAt(v string) *GetSessionScanExecutionResponseBody {
	s.StartedAt = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetStatus(v string) *GetSessionScanExecutionResponseBody {
	s.Status = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetTaskKey(v string) *GetSessionScanExecutionResponseBody {
	s.TaskKey = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetTotalCount(v int32) *GetSessionScanExecutionResponseBody {
	s.TotalCount = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetTriggerType(v string) *GetSessionScanExecutionResponseBody {
	s.TriggerType = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetWindowEnd(v string) *GetSessionScanExecutionResponseBody {
	s.WindowEnd = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) SetWindowStart(v string) *GetSessionScanExecutionResponseBody {
	s.WindowStart = &v
	return s
}

func (s *GetSessionScanExecutionResponseBody) Validate() error {
	return dara.Validate(s)
}

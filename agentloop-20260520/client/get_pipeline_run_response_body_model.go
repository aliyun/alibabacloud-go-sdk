// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPipelineRunResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgentSpaceName(v string) *GetPipelineRunResponseBody
	GetAgentSpaceName() *string
	SetAsyncNodes(v []*GetPipelineRunResponseBodyAsyncNodes) *GetPipelineRunResponseBody
	GetAsyncNodes() []*GetPipelineRunResponseBodyAsyncNodes
	SetAttempt(v int32) *GetPipelineRunResponseBody
	GetAttempt() *int32
	SetBackfill(v *GetPipelineRunResponseBodyBackfill) *GetPipelineRunResponseBody
	GetBackfill() *GetPipelineRunResponseBodyBackfill
	SetBackfillStats(v *GetPipelineRunResponseBodyBackfillStats) *GetPipelineRunResponseBody
	GetBackfillStats() *GetPipelineRunResponseBodyBackfillStats
	SetErrorCode(v string) *GetPipelineRunResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *GetPipelineRunResponseBody
	GetErrorMessage() *string
	SetFinishTime(v string) *GetPipelineRunResponseBody
	GetFinishTime() *string
	SetFromTime(v int64) *GetPipelineRunResponseBody
	GetFromTime() *int64
	SetMaxAttempts(v int32) *GetPipelineRunResponseBody
	GetMaxAttempts() *int32
	SetNextRetryTime(v string) *GetPipelineRunResponseBody
	GetNextRetryTime() *string
	SetNodeExecutions(v []*GetPipelineRunResponseBodyNodeExecutions) *GetPipelineRunResponseBody
	GetNodeExecutions() []*GetPipelineRunResponseBodyNodeExecutions
	SetPipelineName(v string) *GetPipelineRunResponseBody
	GetPipelineName() *string
	SetPipelineSnapshot(v *GetPipelineRunResponseBodyPipelineSnapshot) *GetPipelineRunResponseBody
	GetPipelineSnapshot() *GetPipelineRunResponseBodyPipelineSnapshot
	SetRequestId(v string) *GetPipelineRunResponseBody
	GetRequestId() *string
	SetResults(v map[string]interface{}) *GetPipelineRunResponseBody
	GetResults() map[string]interface{}
	SetRunId(v string) *GetPipelineRunResponseBody
	GetRunId() *string
	SetStartTime(v string) *GetPipelineRunResponseBody
	GetStartTime() *string
	SetStats(v map[string]interface{}) *GetPipelineRunResponseBody
	GetStats() map[string]interface{}
	SetStatus(v string) *GetPipelineRunResponseBody
	GetStatus() *string
	SetTaskVersion(v int32) *GetPipelineRunResponseBody
	GetTaskVersion() *int32
	SetToTime(v int64) *GetPipelineRunResponseBody
	GetToTime() *int64
	SetTotalCount(v int64) *GetPipelineRunResponseBody
	GetTotalCount() *int64
	SetTriggerTime(v string) *GetPipelineRunResponseBody
	GetTriggerTime() *string
	SetTriggerType(v string) *GetPipelineRunResponseBody
	GetTriggerType() *string
}

type GetPipelineRunResponseBody struct {
	// The name of the AgentSpace.
	//
	// example:
	//
	// my-agent-space
	AgentSpaceName *string `json:"agentSpaceName,omitempty" xml:"agentSpaceName,omitempty"`
	// The list of asynchronous node execution statuses.
	AsyncNodes []*GetPipelineRunResponseBodyAsyncNodes `json:"asyncNodes,omitempty" xml:"asyncNodes,omitempty" type:"Repeated"`
	// The current number of retries.
	//
	// example:
	//
	// 0
	Attempt *int32 `json:"attempt,omitempty" xml:"attempt,omitempty"`
	// The frozen configuration for the current backfill.
	Backfill *GetPipelineRunResponseBodyBackfill `json:"backfill,omitempty" xml:"backfill,omitempty" type:"Struct"`
	// The write statistics for the backfill. This applies only to backfills. It indicates the current progress during execution and may be omitted if statistics are not yet available.
	BackfillStats *GetPipelineRunResponseBodyBackfillStats `json:"backfillStats,omitempty" xml:"backfillStats,omitempty" type:"Struct"`
	// The semantic error code.
	//
	// example:
	//
	// ExpressionEvaluationError
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// Failed to evaluate filter expression in node \"node-1\": column \"score\" does not exist.
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The finish time in ISO 8601 UTC format.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mm:ss.SSSZ
	//
	// example:
	//
	// 2026-01-01T00:00:10.000Z
	FinishTime *string `json:"finishTime,omitempty" xml:"finishTime,omitempty"`
	// The start time of the data window in UNIX seconds.
	//
	// example:
	//
	// 1735660800
	FromTime *int64 `json:"fromTime,omitempty" xml:"fromTime,omitempty"`
	// The maximum number of retries.
	//
	// example:
	//
	// 3
	MaxAttempts *int32 `json:"maxAttempts,omitempty" xml:"maxAttempts,omitempty"`
	// The next retry time in ISO 8601 UTC format.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mm:ss.SSSZ
	//
	// example:
	//
	// 2026-01-01T00:01:00.000Z
	NextRetryTime *string `json:"nextRetryTime,omitempty" xml:"nextRetryTime,omitempty"`
	// The list of node execution records.
	NodeExecutions []*GetPipelineRunResponseBodyNodeExecutions `json:"nodeExecutions,omitempty" xml:"nodeExecutions,omitempty" type:"Repeated"`
	// The name of the pipeline.
	//
	// example:
	//
	// my-pipeline
	PipelineName *string `json:"pipelineName,omitempty" xml:"pipelineName,omitempty"`
	// The frozen pipeline configuration snapshot for this run.
	PipelineSnapshot *GetPipelineRunResponseBodyPipelineSnapshot `json:"pipelineSnapshot,omitempty" xml:"pipelineSnapshot,omitempty" type:"Struct"`
	// The request ID used to locate the request during troubleshooting.
	//
	// example:
	//
	// 9ACFB10A-1B2C-3D4E-5F6G-7H8I9J0K1L2M
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The inline run results. This field is returned only when output.inline is set to true during the trigger.
	//
	// example:
	//
	// {"outputRows": 100, "summary": "processed 100 rows, 92 matched", "passed": true}
	Results map[string]interface{} `json:"results,omitempty" xml:"results,omitempty"`
	// Run Id
	//
	// example:
	//
	// run-20260101-0001
	RunId *string `json:"runId,omitempty" xml:"runId,omitempty"`
	// The execution start time in ISO 8601 UTC format.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mm:ss.SSSZ
	//
	// example:
	//
	// 2026-01-01T00:00:01.000Z
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The run statistics, including processedRows (number of processed rows), processedBytes (number of processed bytes), outputRows (number of output rows), outputBytes (number of output bytes), elapsedMs (elapsed time in milliseconds), cpuSec (CPU seconds), cpuCores (number of CPU cores), and tokenCount (number of consumed tokens).
	//
	// example:
	//
	// {"processedRows":1000,"elapsedMs":2500}
	Stats map[string]interface{} `json:"stats,omitempty" xml:"stats,omitempty"`
	// The run status. Valid values: Pending, Running, Succeeded, Failed, and Cancelled.
	//
	// example:
	//
	// Succeeded
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The frozen node version number.
	//
	// example:
	//
	// 1
	TaskVersion *int32 `json:"taskVersion,omitempty" xml:"taskVersion,omitempty"`
	// The end time of the data window in UNIX seconds.
	//
	// example:
	//
	// 1735747200
	ToTime *int64 `json:"toTime,omitempty" xml:"toTime,omitempty"`
	// The total number of input records.
	//
	// example:
	//
	// 100
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
	// The trigger time in ISO 8601 UTC format.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mm:ss.SSSZ
	//
	// example:
	//
	// 2026-01-01T00:00:00.000Z
	TriggerTime *string `json:"triggerTime,omitempty" xml:"triggerTime,omitempty"`
	// The trigger type: Scheduled, Manual, or RunOnce.
	//
	// example:
	//
	// Scheduled
	TriggerType *string `json:"triggerType,omitempty" xml:"triggerType,omitempty"`
}

func (s GetPipelineRunResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetPipelineRunResponseBody) GoString() string {
	return s.String()
}

func (s *GetPipelineRunResponseBody) GetAgentSpaceName() *string {
	return s.AgentSpaceName
}

func (s *GetPipelineRunResponseBody) GetAsyncNodes() []*GetPipelineRunResponseBodyAsyncNodes {
	return s.AsyncNodes
}

func (s *GetPipelineRunResponseBody) GetAttempt() *int32 {
	return s.Attempt
}

func (s *GetPipelineRunResponseBody) GetBackfill() *GetPipelineRunResponseBodyBackfill {
	return s.Backfill
}

func (s *GetPipelineRunResponseBody) GetBackfillStats() *GetPipelineRunResponseBodyBackfillStats {
	return s.BackfillStats
}

func (s *GetPipelineRunResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetPipelineRunResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetPipelineRunResponseBody) GetFinishTime() *string {
	return s.FinishTime
}

func (s *GetPipelineRunResponseBody) GetFromTime() *int64 {
	return s.FromTime
}

func (s *GetPipelineRunResponseBody) GetMaxAttempts() *int32 {
	return s.MaxAttempts
}

func (s *GetPipelineRunResponseBody) GetNextRetryTime() *string {
	return s.NextRetryTime
}

func (s *GetPipelineRunResponseBody) GetNodeExecutions() []*GetPipelineRunResponseBodyNodeExecutions {
	return s.NodeExecutions
}

func (s *GetPipelineRunResponseBody) GetPipelineName() *string {
	return s.PipelineName
}

func (s *GetPipelineRunResponseBody) GetPipelineSnapshot() *GetPipelineRunResponseBodyPipelineSnapshot {
	return s.PipelineSnapshot
}

func (s *GetPipelineRunResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetPipelineRunResponseBody) GetResults() map[string]interface{} {
	return s.Results
}

func (s *GetPipelineRunResponseBody) GetRunId() *string {
	return s.RunId
}

func (s *GetPipelineRunResponseBody) GetStartTime() *string {
	return s.StartTime
}

func (s *GetPipelineRunResponseBody) GetStats() map[string]interface{} {
	return s.Stats
}

func (s *GetPipelineRunResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetPipelineRunResponseBody) GetTaskVersion() *int32 {
	return s.TaskVersion
}

func (s *GetPipelineRunResponseBody) GetToTime() *int64 {
	return s.ToTime
}

func (s *GetPipelineRunResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *GetPipelineRunResponseBody) GetTriggerTime() *string {
	return s.TriggerTime
}

func (s *GetPipelineRunResponseBody) GetTriggerType() *string {
	return s.TriggerType
}

func (s *GetPipelineRunResponseBody) SetAgentSpaceName(v string) *GetPipelineRunResponseBody {
	s.AgentSpaceName = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetAsyncNodes(v []*GetPipelineRunResponseBodyAsyncNodes) *GetPipelineRunResponseBody {
	s.AsyncNodes = v
	return s
}

func (s *GetPipelineRunResponseBody) SetAttempt(v int32) *GetPipelineRunResponseBody {
	s.Attempt = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetBackfill(v *GetPipelineRunResponseBodyBackfill) *GetPipelineRunResponseBody {
	s.Backfill = v
	return s
}

func (s *GetPipelineRunResponseBody) SetBackfillStats(v *GetPipelineRunResponseBodyBackfillStats) *GetPipelineRunResponseBody {
	s.BackfillStats = v
	return s
}

func (s *GetPipelineRunResponseBody) SetErrorCode(v string) *GetPipelineRunResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetErrorMessage(v string) *GetPipelineRunResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetFinishTime(v string) *GetPipelineRunResponseBody {
	s.FinishTime = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetFromTime(v int64) *GetPipelineRunResponseBody {
	s.FromTime = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetMaxAttempts(v int32) *GetPipelineRunResponseBody {
	s.MaxAttempts = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetNextRetryTime(v string) *GetPipelineRunResponseBody {
	s.NextRetryTime = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetNodeExecutions(v []*GetPipelineRunResponseBodyNodeExecutions) *GetPipelineRunResponseBody {
	s.NodeExecutions = v
	return s
}

func (s *GetPipelineRunResponseBody) SetPipelineName(v string) *GetPipelineRunResponseBody {
	s.PipelineName = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetPipelineSnapshot(v *GetPipelineRunResponseBodyPipelineSnapshot) *GetPipelineRunResponseBody {
	s.PipelineSnapshot = v
	return s
}

func (s *GetPipelineRunResponseBody) SetRequestId(v string) *GetPipelineRunResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetResults(v map[string]interface{}) *GetPipelineRunResponseBody {
	s.Results = v
	return s
}

func (s *GetPipelineRunResponseBody) SetRunId(v string) *GetPipelineRunResponseBody {
	s.RunId = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetStartTime(v string) *GetPipelineRunResponseBody {
	s.StartTime = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetStats(v map[string]interface{}) *GetPipelineRunResponseBody {
	s.Stats = v
	return s
}

func (s *GetPipelineRunResponseBody) SetStatus(v string) *GetPipelineRunResponseBody {
	s.Status = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetTaskVersion(v int32) *GetPipelineRunResponseBody {
	s.TaskVersion = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetToTime(v int64) *GetPipelineRunResponseBody {
	s.ToTime = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetTotalCount(v int64) *GetPipelineRunResponseBody {
	s.TotalCount = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetTriggerTime(v string) *GetPipelineRunResponseBody {
	s.TriggerTime = &v
	return s
}

func (s *GetPipelineRunResponseBody) SetTriggerType(v string) *GetPipelineRunResponseBody {
	s.TriggerType = &v
	return s
}

func (s *GetPipelineRunResponseBody) Validate() error {
	if s.AsyncNodes != nil {
		for _, item := range s.AsyncNodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Backfill != nil {
		if err := s.Backfill.Validate(); err != nil {
			return err
		}
	}
	if s.BackfillStats != nil {
		if err := s.BackfillStats.Validate(); err != nil {
			return err
		}
	}
	if s.NodeExecutions != nil {
		for _, item := range s.NodeExecutions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PipelineSnapshot != nil {
		if err := s.PipelineSnapshot.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetPipelineRunResponseBodyAsyncNodes struct {
	// The number of execution attempts.
	//
	// example:
	//
	// 1
	Attempt *int32 `json:"attempt,omitempty" xml:"attempt,omitempty"`
	// The external task ID.
	//
	// example:
	//
	// hs-001
	ExternalTaskId *string `json:"externalTaskId,omitempty" xml:"externalTaskId,omitempty"`
	// The number of failed records.
	//
	// example:
	//
	// 0
	FailedCount *int64 `json:"failedCount,omitempty" xml:"failedCount,omitempty"`
	// The number of consumed input tokens.
	//
	// example:
	//
	// 1200
	InputTokens *int64 `json:"inputTokens,omitempty" xml:"inputTokens,omitempty"`
	// The number of ready work items.
	//
	// example:
	//
	// 10
	ItemReadyCount *int64 `json:"itemReadyCount,omitempty" xml:"itemReadyCount,omitempty"`
	// The latest error message.
	//
	// example:
	//
	// example-error
	LastError *string `json:"lastError,omitempty" xml:"lastError,omitempty"`
	// The node execution ID.
	//
	// example:
	//
	// ne-001
	NodeExecutionId *string `json:"nodeExecutionId,omitempty" xml:"nodeExecutionId,omitempty"`
	// The node ID.
	//
	// example:
	//
	// stage-1
	NodeId *string `json:"nodeId,omitempty" xml:"nodeId,omitempty"`
	// The node type.
	//
	// example:
	//
	// annotation
	NodeType *string `json:"nodeType,omitempty" xml:"nodeType,omitempty"`
	// The number of consumed output tokens.
	//
	// example:
	//
	// 300
	OutputTokens *int64 `json:"outputTokens,omitempty" xml:"outputTokens,omitempty"`
	// The total number of stage records.
	//
	// example:
	//
	// 10
	RecordCount *int64 `json:"recordCount,omitempty" xml:"recordCount,omitempty"`
	// Indicates whether the node has been routed to the downstream stage.
	//
	// example:
	//
	// false
	Routed *bool `json:"routed,omitempty" xml:"routed,omitempty"`
	// The latest signal type.
	//
	// example:
	//
	// STAGE_COMPLETED
	SignalType *string `json:"signalType,omitempty" xml:"signalType,omitempty"`
	// The number of start attempts.
	//
	// example:
	//
	// 1
	StartAttempts *int32 `json:"startAttempts,omitempty" xml:"startAttempts,omitempty"`
	// The asynchronous node status.
	//
	// example:
	//
	// WAITING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The task version number.
	//
	// example:
	//
	// 1
	TaskVersion *int32 `json:"taskVersion,omitempty" xml:"taskVersion,omitempty"`
	// The total number of consumed tokens.
	//
	// example:
	//
	// 1500
	TotalTokens *int64 `json:"totalTokens,omitempty" xml:"totalTokens,omitempty"`
}

func (s GetPipelineRunResponseBodyAsyncNodes) String() string {
	return dara.Prettify(s)
}

func (s GetPipelineRunResponseBodyAsyncNodes) GoString() string {
	return s.String()
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetAttempt() *int32 {
	return s.Attempt
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetExternalTaskId() *string {
	return s.ExternalTaskId
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetFailedCount() *int64 {
	return s.FailedCount
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetInputTokens() *int64 {
	return s.InputTokens
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetItemReadyCount() *int64 {
	return s.ItemReadyCount
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetLastError() *string {
	return s.LastError
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetNodeExecutionId() *string {
	return s.NodeExecutionId
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetNodeId() *string {
	return s.NodeId
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetNodeType() *string {
	return s.NodeType
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetOutputTokens() *int64 {
	return s.OutputTokens
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetRecordCount() *int64 {
	return s.RecordCount
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetRouted() *bool {
	return s.Routed
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetSignalType() *string {
	return s.SignalType
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetStartAttempts() *int32 {
	return s.StartAttempts
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetStatus() *string {
	return s.Status
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetTaskVersion() *int32 {
	return s.TaskVersion
}

func (s *GetPipelineRunResponseBodyAsyncNodes) GetTotalTokens() *int64 {
	return s.TotalTokens
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetAttempt(v int32) *GetPipelineRunResponseBodyAsyncNodes {
	s.Attempt = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetExternalTaskId(v string) *GetPipelineRunResponseBodyAsyncNodes {
	s.ExternalTaskId = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetFailedCount(v int64) *GetPipelineRunResponseBodyAsyncNodes {
	s.FailedCount = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetInputTokens(v int64) *GetPipelineRunResponseBodyAsyncNodes {
	s.InputTokens = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetItemReadyCount(v int64) *GetPipelineRunResponseBodyAsyncNodes {
	s.ItemReadyCount = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetLastError(v string) *GetPipelineRunResponseBodyAsyncNodes {
	s.LastError = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetNodeExecutionId(v string) *GetPipelineRunResponseBodyAsyncNodes {
	s.NodeExecutionId = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetNodeId(v string) *GetPipelineRunResponseBodyAsyncNodes {
	s.NodeId = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetNodeType(v string) *GetPipelineRunResponseBodyAsyncNodes {
	s.NodeType = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetOutputTokens(v int64) *GetPipelineRunResponseBodyAsyncNodes {
	s.OutputTokens = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetRecordCount(v int64) *GetPipelineRunResponseBodyAsyncNodes {
	s.RecordCount = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetRouted(v bool) *GetPipelineRunResponseBodyAsyncNodes {
	s.Routed = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetSignalType(v string) *GetPipelineRunResponseBodyAsyncNodes {
	s.SignalType = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetStartAttempts(v int32) *GetPipelineRunResponseBodyAsyncNodes {
	s.StartAttempts = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetStatus(v string) *GetPipelineRunResponseBodyAsyncNodes {
	s.Status = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetTaskVersion(v int32) *GetPipelineRunResponseBodyAsyncNodes {
	s.TaskVersion = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) SetTotalTokens(v int64) *GetPipelineRunResponseBodyAsyncNodes {
	s.TotalTokens = &v
	return s
}

func (s *GetPipelineRunResponseBodyAsyncNodes) Validate() error {
	return dara.Validate(s)
}

type GetPipelineRunResponseBodyBackfill struct {
	// The UUID v4 confirmed for the current run, which is shared across all windows.
	//
	// example:
	//
	// e806cf4b-3548-45cc-9404-0f1567aa2147
	BackfillId *string `json:"backfillId,omitempty" xml:"backfillId,omitempty"`
	// The business key columns used to match the source table. At least one column must be selected. Records are considered identical only if the values in all selected columns are exactly the same.
	KeyColumns []*string `json:"keyColumns,omitempty" xml:"keyColumns,omitempty" type:"Repeated"`
	// The policy for handling business key conflicts. Valid values: SkipExisting (skips existing records) and UpdateExisting (updates changed writable columns only when the business key uniquely matches). Both policies insert missing records.
	//
	// example:
	//
	// SkipExisting
	OnConflict *string `json:"onConflict,omitempty" xml:"onConflict,omitempty"`
}

func (s GetPipelineRunResponseBodyBackfill) String() string {
	return dara.Prettify(s)
}

func (s GetPipelineRunResponseBodyBackfill) GoString() string {
	return s.String()
}

func (s *GetPipelineRunResponseBodyBackfill) GetBackfillId() *string {
	return s.BackfillId
}

func (s *GetPipelineRunResponseBodyBackfill) GetKeyColumns() []*string {
	return s.KeyColumns
}

func (s *GetPipelineRunResponseBodyBackfill) GetOnConflict() *string {
	return s.OnConflict
}

func (s *GetPipelineRunResponseBodyBackfill) SetBackfillId(v string) *GetPipelineRunResponseBodyBackfill {
	s.BackfillId = &v
	return s
}

func (s *GetPipelineRunResponseBodyBackfill) SetKeyColumns(v []*string) *GetPipelineRunResponseBodyBackfill {
	s.KeyColumns = v
	return s
}

func (s *GetPipelineRunResponseBodyBackfill) SetOnConflict(v string) *GetPipelineRunResponseBodyBackfill {
	s.OnConflict = &v
	return s
}

func (s *GetPipelineRunResponseBodyBackfill) Validate() error {
	return dara.Validate(s)
}

type GetPipelineRunResponseBodyBackfillStats struct {
	// The number of records that cannot be written due to invalid business keys, multiple row matches during overwrites, or different values for the same key on the same page.
	//
	// example:
	//
	// 0
	Conflicts *int64 `json:"conflicts,omitempty" xml:"conflicts,omitempty"`
	// The number of records that are confirmed to be inserted.
	//
	// example:
	//
	// 9
	Inserted *int64 `json:"inserted,omitempty" xml:"inserted,omitempty"`
	// The number of records skipped based on the policy after an existing business key is matched. This includes duplicate inputs with identical content within the same batch.
	//
	// example:
	//
	// 15
	Skipped *int64 `json:"skipped,omitempty" xml:"skipped,omitempty"`
	// The number of records whose write results cannot be confirmed. Verify the destination data first to prevent duplicate writes.
	//
	// example:
	//
	// 0
	Unconfirmed *int64 `json:"unconfirmed,omitempty" xml:"unconfirmed,omitempty"`
	// The number of records that are confirmed to be updated. This value is 0 when the SkipExisting policy is used.
	//
	// example:
	//
	// 0
	Updated *int64 `json:"updated,omitempty" xml:"updated,omitempty"`
}

func (s GetPipelineRunResponseBodyBackfillStats) String() string {
	return dara.Prettify(s)
}

func (s GetPipelineRunResponseBodyBackfillStats) GoString() string {
	return s.String()
}

func (s *GetPipelineRunResponseBodyBackfillStats) GetConflicts() *int64 {
	return s.Conflicts
}

func (s *GetPipelineRunResponseBodyBackfillStats) GetInserted() *int64 {
	return s.Inserted
}

func (s *GetPipelineRunResponseBodyBackfillStats) GetSkipped() *int64 {
	return s.Skipped
}

func (s *GetPipelineRunResponseBodyBackfillStats) GetUnconfirmed() *int64 {
	return s.Unconfirmed
}

func (s *GetPipelineRunResponseBodyBackfillStats) GetUpdated() *int64 {
	return s.Updated
}

func (s *GetPipelineRunResponseBodyBackfillStats) SetConflicts(v int64) *GetPipelineRunResponseBodyBackfillStats {
	s.Conflicts = &v
	return s
}

func (s *GetPipelineRunResponseBodyBackfillStats) SetInserted(v int64) *GetPipelineRunResponseBodyBackfillStats {
	s.Inserted = &v
	return s
}

func (s *GetPipelineRunResponseBodyBackfillStats) SetSkipped(v int64) *GetPipelineRunResponseBodyBackfillStats {
	s.Skipped = &v
	return s
}

func (s *GetPipelineRunResponseBodyBackfillStats) SetUnconfirmed(v int64) *GetPipelineRunResponseBodyBackfillStats {
	s.Unconfirmed = &v
	return s
}

func (s *GetPipelineRunResponseBodyBackfillStats) SetUpdated(v int64) *GetPipelineRunResponseBodyBackfillStats {
	s.Updated = &v
	return s
}

func (s *GetPipelineRunResponseBodyBackfillStats) Validate() error {
	return dara.Validate(s)
}

type GetPipelineRunResponseBodyNodeExecutions struct {
	// The number of execution attempts.
	//
	// example:
	//
	// 1
	Attempt *int32 `json:"attempt,omitempty" xml:"attempt,omitempty"`
	// The completion event identifier.
	//
	// example:
	//
	// evt-001
	CompletionEventId *string `json:"completionEventId,omitempty" xml:"completionEventId,omitempty"`
	// The node error code.
	//
	// example:
	//
	// StageFailed
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The node error message.
	//
	// example:
	//
	// stage execution failed
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The external task ID.
	//
	// example:
	//
	// hs-001
	ExternalTaskId *string `json:"externalTaskId,omitempty" xml:"externalTaskId,omitempty"`
	// The node end time.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-01-01T00:00:10Z
	FinishedAtTime *string `json:"finishedAtTime,omitempty" xml:"finishedAtTime,omitempty"`
	// The number of input records.
	//
	// example:
	//
	// 10
	InputCount *int64 `json:"inputCount,omitempty" xml:"inputCount,omitempty"`
	// The node input data reference.
	InputRef *GetPipelineRunResponseBodyNodeExecutionsInputRef `json:"inputRef,omitempty" xml:"inputRef,omitempty" type:"Struct"`
	// The node execution mode.
	//
	// example:
	//
	// ASYNC
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The node execution ID.
	//
	// example:
	//
	// ne-001
	NodeExecutionId *string `json:"nodeExecutionId,omitempty" xml:"nodeExecutionId,omitempty"`
	// The node ID.
	//
	// example:
	//
	// stage-1
	NodeId *string `json:"nodeId,omitempty" xml:"nodeId,omitempty"`
	// The node type.
	//
	// example:
	//
	// annotation
	NodeType *string `json:"nodeType,omitempty" xml:"nodeType,omitempty"`
	// The node execution order.
	//
	// example:
	//
	// 1
	Order *int32 `json:"order,omitempty" xml:"order,omitempty"`
	// The number of output records.
	//
	// example:
	//
	// 10
	OutputCount *int64 `json:"outputCount,omitempty" xml:"outputCount,omitempty"`
	// The node output data reference.
	OutputRef *GetPipelineRunResponseBodyNodeExecutionsOutputRef `json:"outputRef,omitempty" xml:"outputRef,omitempty" type:"Struct"`
	// The output start resource identifier.
	//
	// example:
	//
	// dataset-001
	OutputStartResource *string `json:"outputStartResource,omitempty" xml:"outputStartResource,omitempty"`
	// The output start sequence number.
	//
	// example:
	//
	// 0
	OutputStartSeq *int64 `json:"outputStartSeq,omitempty" xml:"outputStartSeq,omitempty"`
	// The run ID.
	//
	// example:
	//
	// run-20260101-0001
	RunId *string `json:"runId,omitempty" xml:"runId,omitempty"`
	// The node start time.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-01-01T00:00:01Z
	StartedAtTime *string `json:"startedAtTime,omitempty" xml:"startedAtTime,omitempty"`
	// The node execution status.
	//
	// example:
	//
	// WAITING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The task version number.
	//
	// example:
	//
	// 1
	TaskVersion *int32 `json:"taskVersion,omitempty" xml:"taskVersion,omitempty"`
}

func (s GetPipelineRunResponseBodyNodeExecutions) String() string {
	return dara.Prettify(s)
}

func (s GetPipelineRunResponseBodyNodeExecutions) GoString() string {
	return s.String()
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetAttempt() *int32 {
	return s.Attempt
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetCompletionEventId() *string {
	return s.CompletionEventId
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetExternalTaskId() *string {
	return s.ExternalTaskId
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetFinishedAtTime() *string {
	return s.FinishedAtTime
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetInputCount() *int64 {
	return s.InputCount
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetInputRef() *GetPipelineRunResponseBodyNodeExecutionsInputRef {
	return s.InputRef
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetMode() *string {
	return s.Mode
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetNodeExecutionId() *string {
	return s.NodeExecutionId
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetNodeId() *string {
	return s.NodeId
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetNodeType() *string {
	return s.NodeType
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetOrder() *int32 {
	return s.Order
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetOutputCount() *int64 {
	return s.OutputCount
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetOutputRef() *GetPipelineRunResponseBodyNodeExecutionsOutputRef {
	return s.OutputRef
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetOutputStartResource() *string {
	return s.OutputStartResource
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetOutputStartSeq() *int64 {
	return s.OutputStartSeq
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetRunId() *string {
	return s.RunId
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetStartedAtTime() *string {
	return s.StartedAtTime
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetStatus() *string {
	return s.Status
}

func (s *GetPipelineRunResponseBodyNodeExecutions) GetTaskVersion() *int32 {
	return s.TaskVersion
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetAttempt(v int32) *GetPipelineRunResponseBodyNodeExecutions {
	s.Attempt = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetCompletionEventId(v string) *GetPipelineRunResponseBodyNodeExecutions {
	s.CompletionEventId = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetErrorCode(v string) *GetPipelineRunResponseBodyNodeExecutions {
	s.ErrorCode = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetErrorMessage(v string) *GetPipelineRunResponseBodyNodeExecutions {
	s.ErrorMessage = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetExternalTaskId(v string) *GetPipelineRunResponseBodyNodeExecutions {
	s.ExternalTaskId = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetFinishedAtTime(v string) *GetPipelineRunResponseBodyNodeExecutions {
	s.FinishedAtTime = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetInputCount(v int64) *GetPipelineRunResponseBodyNodeExecutions {
	s.InputCount = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetInputRef(v *GetPipelineRunResponseBodyNodeExecutionsInputRef) *GetPipelineRunResponseBodyNodeExecutions {
	s.InputRef = v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetMode(v string) *GetPipelineRunResponseBodyNodeExecutions {
	s.Mode = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetNodeExecutionId(v string) *GetPipelineRunResponseBodyNodeExecutions {
	s.NodeExecutionId = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetNodeId(v string) *GetPipelineRunResponseBodyNodeExecutions {
	s.NodeId = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetNodeType(v string) *GetPipelineRunResponseBodyNodeExecutions {
	s.NodeType = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetOrder(v int32) *GetPipelineRunResponseBodyNodeExecutions {
	s.Order = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetOutputCount(v int64) *GetPipelineRunResponseBodyNodeExecutions {
	s.OutputCount = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetOutputRef(v *GetPipelineRunResponseBodyNodeExecutionsOutputRef) *GetPipelineRunResponseBodyNodeExecutions {
	s.OutputRef = v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetOutputStartResource(v string) *GetPipelineRunResponseBodyNodeExecutions {
	s.OutputStartResource = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetOutputStartSeq(v int64) *GetPipelineRunResponseBodyNodeExecutions {
	s.OutputStartSeq = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetRunId(v string) *GetPipelineRunResponseBodyNodeExecutions {
	s.RunId = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetStartedAtTime(v string) *GetPipelineRunResponseBodyNodeExecutions {
	s.StartedAtTime = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetStatus(v string) *GetPipelineRunResponseBodyNodeExecutions {
	s.Status = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) SetTaskVersion(v int32) *GetPipelineRunResponseBodyNodeExecutions {
	s.TaskVersion = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutions) Validate() error {
	if s.InputRef != nil {
		if err := s.InputRef.Validate(); err != nil {
			return err
		}
	}
	if s.OutputRef != nil {
		if err := s.OutputRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetPipelineRunResponseBodyNodeExecutionsInputRef struct {
	// The immutable data boundary identifier.
	//
	// example:
	//
	// v1
	Boundary *string `json:"boundary,omitempty" xml:"boundary,omitempty"`
	// The data digest.
	//
	// example:
	//
	// sha256:abcdef
	Digest *string `json:"digest,omitempty" xml:"digest,omitempty"`
	// The reference data type.
	//
	// example:
	//
	// dataset
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The data owner identifier.
	//
	// example:
	//
	// 1234567890123456
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// The data resource identifier.
	//
	// example:
	//
	// dataset-001
	Resource *string `json:"resource,omitempty" xml:"resource,omitempty"`
	// The data schema version.
	//
	// example:
	//
	// 1
	SchemaVersion *string `json:"schemaVersion,omitempty" xml:"schemaVersion,omitempty"`
}

func (s GetPipelineRunResponseBodyNodeExecutionsInputRef) String() string {
	return dara.Prettify(s)
}

func (s GetPipelineRunResponseBodyNodeExecutionsInputRef) GoString() string {
	return s.String()
}

func (s *GetPipelineRunResponseBodyNodeExecutionsInputRef) GetBoundary() *string {
	return s.Boundary
}

func (s *GetPipelineRunResponseBodyNodeExecutionsInputRef) GetDigest() *string {
	return s.Digest
}

func (s *GetPipelineRunResponseBodyNodeExecutionsInputRef) GetKind() *string {
	return s.Kind
}

func (s *GetPipelineRunResponseBodyNodeExecutionsInputRef) GetOwner() *string {
	return s.Owner
}

func (s *GetPipelineRunResponseBodyNodeExecutionsInputRef) GetResource() *string {
	return s.Resource
}

func (s *GetPipelineRunResponseBodyNodeExecutionsInputRef) GetSchemaVersion() *string {
	return s.SchemaVersion
}

func (s *GetPipelineRunResponseBodyNodeExecutionsInputRef) SetBoundary(v string) *GetPipelineRunResponseBodyNodeExecutionsInputRef {
	s.Boundary = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutionsInputRef) SetDigest(v string) *GetPipelineRunResponseBodyNodeExecutionsInputRef {
	s.Digest = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutionsInputRef) SetKind(v string) *GetPipelineRunResponseBodyNodeExecutionsInputRef {
	s.Kind = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutionsInputRef) SetOwner(v string) *GetPipelineRunResponseBodyNodeExecutionsInputRef {
	s.Owner = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutionsInputRef) SetResource(v string) *GetPipelineRunResponseBodyNodeExecutionsInputRef {
	s.Resource = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutionsInputRef) SetSchemaVersion(v string) *GetPipelineRunResponseBodyNodeExecutionsInputRef {
	s.SchemaVersion = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutionsInputRef) Validate() error {
	return dara.Validate(s)
}

type GetPipelineRunResponseBodyNodeExecutionsOutputRef struct {
	// The immutable data boundary identifier.
	//
	// example:
	//
	// v1
	Boundary *string `json:"boundary,omitempty" xml:"boundary,omitempty"`
	// The data digest.
	//
	// example:
	//
	// sha256:abcdef
	Digest *string `json:"digest,omitempty" xml:"digest,omitempty"`
	// The reference data type.
	//
	// example:
	//
	// dataset
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The data owner identifier.
	//
	// example:
	//
	// 1234567890123456
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// The data resource identifier.
	//
	// example:
	//
	// dataset-001
	Resource *string `json:"resource,omitempty" xml:"resource,omitempty"`
	// The data schema version.
	//
	// example:
	//
	// 1
	SchemaVersion *string `json:"schemaVersion,omitempty" xml:"schemaVersion,omitempty"`
}

func (s GetPipelineRunResponseBodyNodeExecutionsOutputRef) String() string {
	return dara.Prettify(s)
}

func (s GetPipelineRunResponseBodyNodeExecutionsOutputRef) GoString() string {
	return s.String()
}

func (s *GetPipelineRunResponseBodyNodeExecutionsOutputRef) GetBoundary() *string {
	return s.Boundary
}

func (s *GetPipelineRunResponseBodyNodeExecutionsOutputRef) GetDigest() *string {
	return s.Digest
}

func (s *GetPipelineRunResponseBodyNodeExecutionsOutputRef) GetKind() *string {
	return s.Kind
}

func (s *GetPipelineRunResponseBodyNodeExecutionsOutputRef) GetOwner() *string {
	return s.Owner
}

func (s *GetPipelineRunResponseBodyNodeExecutionsOutputRef) GetResource() *string {
	return s.Resource
}

func (s *GetPipelineRunResponseBodyNodeExecutionsOutputRef) GetSchemaVersion() *string {
	return s.SchemaVersion
}

func (s *GetPipelineRunResponseBodyNodeExecutionsOutputRef) SetBoundary(v string) *GetPipelineRunResponseBodyNodeExecutionsOutputRef {
	s.Boundary = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutionsOutputRef) SetDigest(v string) *GetPipelineRunResponseBodyNodeExecutionsOutputRef {
	s.Digest = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutionsOutputRef) SetKind(v string) *GetPipelineRunResponseBodyNodeExecutionsOutputRef {
	s.Kind = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutionsOutputRef) SetOwner(v string) *GetPipelineRunResponseBodyNodeExecutionsOutputRef {
	s.Owner = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutionsOutputRef) SetResource(v string) *GetPipelineRunResponseBodyNodeExecutionsOutputRef {
	s.Resource = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutionsOutputRef) SetSchemaVersion(v string) *GetPipelineRunResponseBodyNodeExecutionsOutputRef {
	s.SchemaVersion = &v
	return s
}

func (s *GetPipelineRunResponseBodyNodeExecutionsOutputRef) Validate() error {
	return dara.Validate(s)
}

type GetPipelineRunResponseBodyPipelineSnapshot struct {
	// The list of frozen orchestration nodes.
	Nodes []*GetPipelineRunResponseBodyPipelineSnapshotNodes `json:"nodes,omitempty" xml:"nodes,omitempty" type:"Repeated"`
}

func (s GetPipelineRunResponseBodyPipelineSnapshot) String() string {
	return dara.Prettify(s)
}

func (s GetPipelineRunResponseBodyPipelineSnapshot) GoString() string {
	return s.String()
}

func (s *GetPipelineRunResponseBodyPipelineSnapshot) GetNodes() []*GetPipelineRunResponseBodyPipelineSnapshotNodes {
	return s.Nodes
}

func (s *GetPipelineRunResponseBodyPipelineSnapshot) SetNodes(v []*GetPipelineRunResponseBodyPipelineSnapshotNodes) *GetPipelineRunResponseBodyPipelineSnapshot {
	s.Nodes = v
	return s
}

func (s *GetPipelineRunResponseBodyPipelineSnapshot) Validate() error {
	if s.Nodes != nil {
		for _, item := range s.Nodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetPipelineRunResponseBodyPipelineSnapshotNodes struct {
	// The node ID.
	//
	// example:
	//
	// stage-1
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The node parameters in a key-value structure, which vary depending on the node type.
	//
	// example:
	//
	// {"stageId":"stage-1"}
	Parameters map[string]interface{} `json:"parameters,omitempty" xml:"parameters,omitempty"`
	// The node path.
	//
	// example:
	//
	// /stage-1
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The node type.
	//
	// example:
	//
	// annotation
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetPipelineRunResponseBodyPipelineSnapshotNodes) String() string {
	return dara.Prettify(s)
}

func (s GetPipelineRunResponseBodyPipelineSnapshotNodes) GoString() string {
	return s.String()
}

func (s *GetPipelineRunResponseBodyPipelineSnapshotNodes) GetId() *string {
	return s.Id
}

func (s *GetPipelineRunResponseBodyPipelineSnapshotNodes) GetParameters() map[string]interface{} {
	return s.Parameters
}

func (s *GetPipelineRunResponseBodyPipelineSnapshotNodes) GetPath() *string {
	return s.Path
}

func (s *GetPipelineRunResponseBodyPipelineSnapshotNodes) GetType() *string {
	return s.Type
}

func (s *GetPipelineRunResponseBodyPipelineSnapshotNodes) SetId(v string) *GetPipelineRunResponseBodyPipelineSnapshotNodes {
	s.Id = &v
	return s
}

func (s *GetPipelineRunResponseBodyPipelineSnapshotNodes) SetParameters(v map[string]interface{}) *GetPipelineRunResponseBodyPipelineSnapshotNodes {
	s.Parameters = v
	return s
}

func (s *GetPipelineRunResponseBodyPipelineSnapshotNodes) SetPath(v string) *GetPipelineRunResponseBodyPipelineSnapshotNodes {
	s.Path = &v
	return s
}

func (s *GetPipelineRunResponseBodyPipelineSnapshotNodes) SetType(v string) *GetPipelineRunResponseBodyPipelineSnapshotNodes {
	s.Type = &v
	return s
}

func (s *GetPipelineRunResponseBodyPipelineSnapshotNodes) Validate() error {
	return dara.Validate(s)
}

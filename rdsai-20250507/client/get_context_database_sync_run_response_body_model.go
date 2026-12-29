// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetContextDatabaseSyncRunResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetContextDatabaseSyncRunResponseBody
	GetCode() *string
	SetData(v *GetContextDatabaseSyncRunResponseBodyData) *GetContextDatabaseSyncRunResponseBody
	GetData() *GetContextDatabaseSyncRunResponseBodyData
	SetHttpStatusCode(v int64) *GetContextDatabaseSyncRunResponseBody
	GetHttpStatusCode() *int64
	SetMessage(v string) *GetContextDatabaseSyncRunResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetContextDatabaseSyncRunResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetContextDatabaseSyncRunResponseBody
	GetSuccess() *bool
}

type GetContextDatabaseSyncRunResponseBody struct {
	// The error code.
	//
	// example:
	//
	// Sample value
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	Data *GetContextDatabaseSyncRunResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 1
	HttpStatusCode *int64 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The message.
	//
	// example:
	//
	// Sample value
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// id-001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetContextDatabaseSyncRunResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetContextDatabaseSyncRunResponseBody) GoString() string {
	return s.String()
}

func (s *GetContextDatabaseSyncRunResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetContextDatabaseSyncRunResponseBody) GetData() *GetContextDatabaseSyncRunResponseBodyData {
	return s.Data
}

func (s *GetContextDatabaseSyncRunResponseBody) GetHttpStatusCode() *int64 {
	return s.HttpStatusCode
}

func (s *GetContextDatabaseSyncRunResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetContextDatabaseSyncRunResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetContextDatabaseSyncRunResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetContextDatabaseSyncRunResponseBody) SetCode(v string) *GetContextDatabaseSyncRunResponseBody {
	s.Code = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBody) SetData(v *GetContextDatabaseSyncRunResponseBodyData) *GetContextDatabaseSyncRunResponseBody {
	s.Data = v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBody) SetHttpStatusCode(v int64) *GetContextDatabaseSyncRunResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBody) SetMessage(v string) *GetContextDatabaseSyncRunResponseBody {
	s.Message = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBody) SetRequestId(v string) *GetContextDatabaseSyncRunResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBody) SetSuccess(v bool) *GetContextDatabaseSyncRunResponseBody {
	s.Success = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetContextDatabaseSyncRunResponseBodyData struct {
	// The number of attempts.
	//
	// example:
	//
	// 1
	Attempt *int32 `json:"Attempt,omitempty" xml:"Attempt,omitempty"`
	// The time when the cancellation was requested.
	//
	// example:
	//
	// 2026-09-23T10:00:00+08:00
	CancelRequestedAt *string `json:"CancelRequestedAt,omitempty" xml:"CancelRequestedAt,omitempty"`
	// Indicates whether the run is a dry run.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The end time.
	//
	// example:
	//
	// 2026-09-23T10:00:00+08:00
	FinishedAt *string `json:"FinishedAt,omitempty" xml:"FinishedAt,omitempty"`
	// Indicates whether this run is a forced resynchronization. Runs created before the forced resynchronization feature was released return false.
	Force *bool `json:"Force,omitempty" xml:"Force,omitempty"`
	// The configuration version number of the import job.
	//
	// example:
	//
	// 3
	JobConfigVersion *int32 `json:"JobConfigVersion,omitempty" xml:"JobConfigVersion,omitempty"`
	// The job ID, which is a system-generated UUID.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The name of the import job.
	//
	// example:
	//
	// R&D team document import
	JobName *string `json:"JobName,omitempty" xml:"JobName,omitempty"`
	// The ID of the destination knowledge base.
	//
	// example:
	//
	// kb-as1llqmkol****
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// The latest error message.
	//
	// example:
	//
	// The data source authorization has expired
	LastError *string `json:"LastError,omitempty" xml:"LastError,omitempty"`
	// The plugin reference.
	//
	// example:
	//
	// dingtalk@1.0.0
	PluginRef *string `json:"PluginRef,omitempty" xml:"PluginRef,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1B2C3D4E-5F6A-4B7C-8D9E-0F1A2B3C4D5E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The run ID, which is a system-generated UUID.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
	// The scheduled run time.
	//
	// example:
	//
	// 2026-09-23T10:00:00+08:00
	ScheduledAt *string `json:"ScheduledAt,omitempty" xml:"ScheduledAt,omitempty"`
	// The start time.
	//
	// example:
	//
	// 2026-09-23T10:00:00+08:00
	StartedAt *string `json:"StartedAt,omitempty" xml:"StartedAt,omitempty"`
	// The run status. Valid values: queued, running, cancelling, succeeded, partial, failed, cancelled, skipped, and dead.
	//
	// example:
	//
	// running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The summary of the run results.
	//
	// example:
	//
	// {"uploaded":12,"unchanged":3,"skipped":1,"deferred":0,"failed":0,"processing":0}
	Summary *GetContextDatabaseSyncRunResponseBodyDataSummary `json:"Summary,omitempty" xml:"Summary,omitempty" type:"Struct"`
	// The trigger method of the run. Valid values: manual, schedule, and retry.
	//
	// example:
	//
	// manual
	Trigger *string `json:"Trigger,omitempty" xml:"Trigger,omitempty"`
}

func (s GetContextDatabaseSyncRunResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetContextDatabaseSyncRunResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetAttempt() *int32 {
	return s.Attempt
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetCancelRequestedAt() *string {
	return s.CancelRequestedAt
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetDryRun() *bool {
	return s.DryRun
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetFinishedAt() *string {
	return s.FinishedAt
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetForce() *bool {
	return s.Force
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetJobConfigVersion() *int32 {
	return s.JobConfigVersion
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetJobId() *string {
	return s.JobId
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetJobName() *string {
	return s.JobName
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetLastError() *string {
	return s.LastError
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetPluginRef() *string {
	return s.PluginRef
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetRunId() *string {
	return s.RunId
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetScheduledAt() *string {
	return s.ScheduledAt
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetStartedAt() *string {
	return s.StartedAt
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetSummary() *GetContextDatabaseSyncRunResponseBodyDataSummary {
	return s.Summary
}

func (s *GetContextDatabaseSyncRunResponseBodyData) GetTrigger() *string {
	return s.Trigger
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetAttempt(v int32) *GetContextDatabaseSyncRunResponseBodyData {
	s.Attempt = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetCancelRequestedAt(v string) *GetContextDatabaseSyncRunResponseBodyData {
	s.CancelRequestedAt = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetDryRun(v bool) *GetContextDatabaseSyncRunResponseBodyData {
	s.DryRun = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetFinishedAt(v string) *GetContextDatabaseSyncRunResponseBodyData {
	s.FinishedAt = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetForce(v bool) *GetContextDatabaseSyncRunResponseBodyData {
	s.Force = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetJobConfigVersion(v int32) *GetContextDatabaseSyncRunResponseBodyData {
	s.JobConfigVersion = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetJobId(v string) *GetContextDatabaseSyncRunResponseBodyData {
	s.JobId = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetJobName(v string) *GetContextDatabaseSyncRunResponseBodyData {
	s.JobName = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetKnowledgeBaseId(v string) *GetContextDatabaseSyncRunResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetLastError(v string) *GetContextDatabaseSyncRunResponseBodyData {
	s.LastError = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetPluginRef(v string) *GetContextDatabaseSyncRunResponseBodyData {
	s.PluginRef = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetRequestId(v string) *GetContextDatabaseSyncRunResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetRunId(v string) *GetContextDatabaseSyncRunResponseBodyData {
	s.RunId = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetScheduledAt(v string) *GetContextDatabaseSyncRunResponseBodyData {
	s.ScheduledAt = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetStartedAt(v string) *GetContextDatabaseSyncRunResponseBodyData {
	s.StartedAt = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetStatus(v string) *GetContextDatabaseSyncRunResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetSummary(v *GetContextDatabaseSyncRunResponseBodyDataSummary) *GetContextDatabaseSyncRunResponseBodyData {
	s.Summary = v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) SetTrigger(v string) *GetContextDatabaseSyncRunResponseBodyData {
	s.Trigger = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyData) Validate() error {
	if s.Summary != nil {
		if err := s.Summary.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetContextDatabaseSyncRunResponseBodyDataSummary struct {
	// The number of cancelled items.
	//
	// example:
	//
	// 0
	Cancelled *int32 `json:"Cancelled,omitempty" xml:"Cancelled,omitempty"`
	// The number of deferred items.
	//
	// example:
	//
	// 0
	Deferred *int32 `json:"Deferred,omitempty" xml:"Deferred,omitempty"`
	// The number of failed items.
	//
	// example:
	//
	// 0
	Failed *int32 `json:"Failed,omitempty" xml:"Failed,omitempty"`
	// The number of items with updated metadata.
	//
	// example:
	//
	// 2
	MetadataUpdated *int32 `json:"MetadataUpdated,omitempty" xml:"MetadataUpdated,omitempty"`
	// The summary statistics of source directory node synchronization. This field is returned only when the job is configured with structureMode=source-tree or sourceDeletion=delete-confirmed.
	Nodes *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes `json:"Nodes,omitempty" xml:"Nodes,omitempty" type:"Struct"`
	// The number of items being processed.
	//
	// example:
	//
	// 1
	Processing *int32 `json:"Processing,omitempty" xml:"Processing,omitempty"`
	// The number of skipped items.
	//
	// example:
	//
	// 1
	Skipped *int32 `json:"Skipped,omitempty" xml:"Skipped,omitempty"`
	// The number of unchanged items.
	//
	// example:
	//
	// 3
	Unchanged *int32 `json:"Unchanged,omitempty" xml:"Unchanged,omitempty"`
	// The number of accepted items.
	//
	// example:
	//
	// 12
	UploadAccepted *int32 `json:"UploadAccepted,omitempty" xml:"UploadAccepted,omitempty"`
	// The number of uploaded items.
	//
	// example:
	//
	// 12
	Uploaded *int32 `json:"Uploaded,omitempty" xml:"Uploaded,omitempty"`
}

func (s GetContextDatabaseSyncRunResponseBodyDataSummary) String() string {
	return dara.Prettify(s)
}

func (s GetContextDatabaseSyncRunResponseBodyDataSummary) GoString() string {
	return s.String()
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) GetCancelled() *int32 {
	return s.Cancelled
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) GetDeferred() *int32 {
	return s.Deferred
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) GetFailed() *int32 {
	return s.Failed
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) GetMetadataUpdated() *int32 {
	return s.MetadataUpdated
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) GetNodes() *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes {
	return s.Nodes
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) GetProcessing() *int32 {
	return s.Processing
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) GetSkipped() *int32 {
	return s.Skipped
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) GetUnchanged() *int32 {
	return s.Unchanged
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) GetUploadAccepted() *int32 {
	return s.UploadAccepted
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) GetUploaded() *int32 {
	return s.Uploaded
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) SetCancelled(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummary {
	s.Cancelled = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) SetDeferred(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummary {
	s.Deferred = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) SetFailed(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummary {
	s.Failed = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) SetMetadataUpdated(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummary {
	s.MetadataUpdated = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) SetNodes(v *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) *GetContextDatabaseSyncRunResponseBodyDataSummary {
	s.Nodes = v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) SetProcessing(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummary {
	s.Processing = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) SetSkipped(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummary {
	s.Skipped = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) SetUnchanged(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummary {
	s.Unchanged = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) SetUploadAccepted(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummary {
	s.UploadAccepted = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) SetUploaded(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummary {
	s.Uploaded = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummary) Validate() error {
	if s.Nodes != nil {
		if err := s.Nodes.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetContextDatabaseSyncRunResponseBodyDataSummaryNodes struct {
	// The number of node operations that were written and confirmed by read-back during this run, including creating folders, creating or binding documents, and updating node names or locations.
	//
	// example:
	//
	// 5
	Applied *int32 `json:"Applied,omitempty" xml:"Applied,omitempty"`
	// The number of nodes that failed to synchronize because target-side validation failed or writes were rejected. Each node is counted only once. For specific reasons, see the run details.
	//
	// example:
	//
	// 1
	Blocked *int32 `json:"Blocked,omitempty" xml:"Blocked,omitempty"`
	// The number of nodes whose names or locations on the target side are inconsistent with the source side, and for which user modifications are retained according to the conflict policy.
	//
	// example:
	//
	// 0
	Conflicts *int32 `json:"Conflicts,omitempty" xml:"Conflicts,omitempty"`
	// The number of documents that are confirmed deleted on the source side, for which deletion has been initiated on the target side and is pending completion.
	//
	// example:
	//
	// 1
	DeletePending *int32 `json:"DeletePending,omitempty" xml:"DeletePending,omitempty"`
	// The number of folders that are confirmed deleted on the source side and have been deleted and confirmed non-existent on the target side.
	//
	// example:
	//
	// 2
	Deleted *int32 `json:"Deleted,omitempty" xml:"Deleted,omitempty"`
	// The number of source directory nodes observed during this run, deduplicated by source node keys.
	//
	// example:
	//
	// 12
	Observed *int32 `json:"Observed,omitempty" xml:"Observed,omitempty"`
	// The number of nodes that are confirmed deleted on the source side but retained on the target side according to the keep policy.
	//
	// example:
	//
	// 0
	Retained *int32 `json:"Retained,omitempty" xml:"Retained,omitempty"`
	// Indicates whether the source directory was fully scanned during this run. If this value is false, deletions on the source side are not processed. The related judgments are deferred to the next full scan run, and the run status is partial.
	//
	// example:
	//
	// true
	ScanComplete *bool `json:"ScanComplete,omitempty" xml:"ScanComplete,omitempty"`
	// The number of source nodes whose corresponding nodes no longer exist on the target side, usually because they were manually deleted by users. These nodes are not automatically rebuilt.
	//
	// example:
	//
	// 1
	TargetAbsent *int32 `json:"TargetAbsent,omitempty" xml:"TargetAbsent,omitempty"`
}

func (s GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) String() string {
	return dara.Prettify(s)
}

func (s GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) GoString() string {
	return s.String()
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) GetApplied() *int32 {
	return s.Applied
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) GetBlocked() *int32 {
	return s.Blocked
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) GetConflicts() *int32 {
	return s.Conflicts
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) GetDeletePending() *int32 {
	return s.DeletePending
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) GetDeleted() *int32 {
	return s.Deleted
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) GetObserved() *int32 {
	return s.Observed
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) GetRetained() *int32 {
	return s.Retained
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) GetScanComplete() *bool {
	return s.ScanComplete
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) GetTargetAbsent() *int32 {
	return s.TargetAbsent
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) SetApplied(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes {
	s.Applied = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) SetBlocked(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes {
	s.Blocked = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) SetConflicts(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes {
	s.Conflicts = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) SetDeletePending(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes {
	s.DeletePending = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) SetDeleted(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes {
	s.Deleted = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) SetObserved(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes {
	s.Observed = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) SetRetained(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes {
	s.Retained = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) SetScanComplete(v bool) *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes {
	s.ScanComplete = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) SetTargetAbsent(v int32) *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes {
	s.TargetAbsent = &v
	return s
}

func (s *GetContextDatabaseSyncRunResponseBodyDataSummaryNodes) Validate() error {
	return dara.Validate(s)
}

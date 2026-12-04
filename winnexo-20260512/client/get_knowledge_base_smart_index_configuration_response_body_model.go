// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetKnowledgeBaseSmartIndexConfigurationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetArtifacts(v *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetArtifacts() *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts
	SetBillingId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetBillingId() *string
	SetCode(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetCode() *string
	SetDirectoryId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetDirectoryId() *string
	SetEnabled(v bool) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetEnabled() *bool
	SetLastError(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetLastError() *string
	SetLastSuccessTaskId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetLastSuccessTaskId() *string
	SetLifecycle(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetLifecycle() *string
	SetMessage(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetRequestId() *string
	SetRevision(v int64) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetRevision() *int64
	SetSchedule(v *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetSchedule() *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule
	SetTargetDirId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetTargetDirId() *string
	SetTask(v *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) *GetKnowledgeBaseSmartIndexConfigurationResponseBody
	GetTask() *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask
}

type GetKnowledgeBaseSmartIndexConfigurationResponseBody struct {
	// The references to published smart index artifacts. This value is empty if no artifacts are available or if the configuration is disabled. Internal storage credentials are not included.
	Artifacts *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts `json:"artifacts,omitempty" xml:"artifacts,omitempty" type:"Struct"`
	// The bill ID of the current or most recent task. This value is empty if no corresponding task exists. The presence of a bill ID does not indicate that the deduction is complete.
	//
	// example:
	//
	// billing-example
	BillingId *string `json:"billingId,omitempty" xml:"billingId,omitempty"`
	// The business status code. A value of 200 indicates success. If the request fails, a specific business error code is returned.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business ID of the root directory of the enterprise knowledge base. Subsequent configuration operations use this ID.
	//
	// example:
	//
	// kb-example
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// Specifies whether the LLM Wiki smart index is enabled. This parameter indicates the configuration toggle and does not indicate that the build task is complete.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The description of the most recent configuration or scan error. This value is empty if no errors occurred.
	//
	// example:
	//
	// Automatic scan failed
	LastError *string `json:"lastError,omitempty" xml:"lastError,omitempty"`
	// The business ID of the most recent successful build task. This value is empty if no successful task exists.
	//
	// example:
	//
	// 0123456789abcdef0123456789abcdef
	LastSuccessTaskId *string `json:"lastSuccessTaskId,omitempty" xml:"lastSuccessTaskId,omitempty"`
	// The configuration lifecycle. Valid values:
	//
	// - DISABLED: The configuration is disabled.
	//
	// - ENABLED: The configuration is enabled.
	//
	// - DISABLING: Artifacts are being cleaned up after the configuration is disabled.
	//
	// example:
	//
	// ENABLED
	Lifecycle *string `json:"lifecycle,omitempty" xml:"lifecycle,omitempty"`
	// The response message. The value is success if the request is successful. If the request fails, this parameter describes the cause of the error.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request tracking ID. You can use this ID to troubleshoot issues with the current call.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The current configuration version. Submit this value as expectedRevision during the next update. The value is 0 if not configured, and increments by 1 after each successful save.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
	// The automatic execution plan. If cronExpression is empty, manual execution is used.
	Schedule *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule `json:"schedule,omitempty" xml:"schedule,omitempty" type:"Struct"`
	// The business ID of the smart index artifact directory. This value is empty if no artifact directory exists or if the configuration is disabled.
	//
	// example:
	//
	// kb-artifacts-example
	TargetDirId *string `json:"targetDirId,omitempty" xml:"targetDirId,omitempty"`
	// The task status generated by the current save operation, or the current or most recent task status returned by the read operation. This value is empty if no corresponding task exists.
	Task *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask `json:"task,omitempty" xml:"task,omitempty" type:"Struct"`
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBody) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetArtifacts() *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts {
	return s.Artifacts
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetBillingId() *string {
	return s.BillingId
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetLastError() *string {
	return s.LastError
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetLastSuccessTaskId() *string {
	return s.LastSuccessTaskId
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetLifecycle() *string {
	return s.Lifecycle
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetRevision() *int64 {
	return s.Revision
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetSchedule() *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule {
	return s.Schedule
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetTargetDirId() *string {
	return s.TargetDirId
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) GetTask() *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	return s.Task
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetArtifacts(v *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.Artifacts = v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetBillingId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.BillingId = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetCode(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.Code = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetDirectoryId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.DirectoryId = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetEnabled(v bool) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.Enabled = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetLastError(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.LastError = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetLastSuccessTaskId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.LastSuccessTaskId = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetLifecycle(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.Lifecycle = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetMessage(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.Message = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetRequestId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetRevision(v int64) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.Revision = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetSchedule(v *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.Schedule = v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetTargetDirId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.TargetDirId = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) SetTask(v *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) *GetKnowledgeBaseSmartIndexConfigurationResponseBody {
	s.Task = v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBody) Validate() error {
	if s.Artifacts != nil {
		if err := s.Artifacts.Validate(); err != nil {
			return err
		}
	}
	if s.Schedule != nil {
		if err := s.Schedule.Validate(); err != nil {
			return err
		}
	}
	if s.Task != nil {
		if err := s.Task.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts struct {
	// The resource reference for knowledge insights. This value is empty if the artifact is not yet available.
	KnowledgeInsights *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsKnowledgeInsights `json:"knowledgeInsights,omitempty" xml:"knowledgeInsights,omitempty" type:"Struct"`
	// The reference to the directory where topic cards are located. This value is empty if the artifact is not yet available.
	TopicCards *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicCards `json:"topicCards,omitempty" xml:"topicCards,omitempty" type:"Struct"`
	// The resource reference for the topic graph. This value is empty if the artifact is not yet available.
	TopicGraph *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicGraph `json:"topicGraph,omitempty" xml:"topicGraph,omitempty" type:"Struct"`
	// The resource reference for the topic overview. This value is empty if the artifact is not yet available.
	TopicOverview *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicOverview `json:"topicOverview,omitempty" xml:"topicOverview,omitempty" type:"Struct"`
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts) GetKnowledgeInsights() *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsKnowledgeInsights {
	return s.KnowledgeInsights
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts) GetTopicCards() *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicCards {
	return s.TopicCards
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts) GetTopicGraph() *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicGraph {
	return s.TopicGraph
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts) GetTopicOverview() *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicOverview {
	return s.TopicOverview
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts) SetKnowledgeInsights(v *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsKnowledgeInsights) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts {
	s.KnowledgeInsights = v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts) SetTopicCards(v *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicCards) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts {
	s.TopicCards = v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts) SetTopicGraph(v *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicGraph) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts {
	s.TopicGraph = v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts) SetTopicOverview(v *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicOverview) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts {
	s.TopicOverview = v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifacts) Validate() error {
	if s.KnowledgeInsights != nil {
		if err := s.KnowledgeInsights.Validate(); err != nil {
			return err
		}
	}
	if s.TopicCards != nil {
		if err := s.TopicCards.Validate(); err != nil {
			return err
		}
	}
	if s.TopicGraph != nil {
		if err := s.TopicGraph.Validate(); err != nil {
			return err
		}
	}
	if s.TopicOverview != nil {
		if err := s.TopicOverview.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsKnowledgeInsights struct {
	// The business ID of the knowledge insights resource.
	//
	// example:
	//
	// 2001187
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsKnowledgeInsights) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsKnowledgeInsights) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsKnowledgeInsights) GetSourceId() *string {
	return s.SourceId
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsKnowledgeInsights) SetSourceId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsKnowledgeInsights {
	s.SourceId = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsKnowledgeInsights) Validate() error {
	return dara.Validate(s)
}

type GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicCards struct {
	// The business ID of the topic cards artifact directory.
	//
	// example:
	//
	// kb-topic-cards-example
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicCards) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicCards) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicCards) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicCards) SetDirectoryId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicCards {
	s.DirectoryId = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicCards) Validate() error {
	return dara.Validate(s)
}

type GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicGraph struct {
	// The business ID of the topic graph resource.
	//
	// example:
	//
	// 2001085
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicGraph) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicGraph) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicGraph) GetSourceId() *string {
	return s.SourceId
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicGraph) SetSourceId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicGraph {
	s.SourceId = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicGraph) Validate() error {
	return dara.Validate(s)
}

type GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicOverview struct {
	// The business ID of the topic overview resource.
	//
	// example:
	//
	// 2001186
	SourceId *string `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicOverview) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicOverview) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicOverview) GetSourceId() *string {
	return s.SourceId
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicOverview) SetSourceId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicOverview {
	s.SourceId = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyArtifactsTopicOverview) Validate() error {
	return dara.Validate(s)
}

type GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule struct {
	// The current five-part cron expression for the automatic execution plan. An empty value indicates manual execution.
	//
	// example:
	//
	// 0 2 	- 	- *
	CronExpression *string `json:"cronExpression,omitempty" xml:"cronExpression,omitempty"`
	// The next scheduled execution time in ISO 8601 format. This value is empty if no automatic plan is configured.
	//
	// example:
	//
	// 2026-11-19T02:00:00+08:00
	NextRunAt *string `json:"nextRunAt,omitempty" xml:"nextRunAt,omitempty"`
	// The IANA time zone name for the execution plan. The default value is Asia/Shanghai if not configured.
	//
	// example:
	//
	// Asia/Shanghai
	Timezone *string `json:"timezone,omitempty" xml:"timezone,omitempty"`
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule) GetCronExpression() *string {
	return s.CronExpression
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule) GetNextRunAt() *string {
	return s.NextRunAt
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule) GetTimezone() *string {
	return s.Timezone
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule) SetCronExpression(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule {
	s.CronExpression = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule) SetNextRunAt(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule {
	s.NextRunAt = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule) SetTimezone(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule {
	s.Timezone = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodySchedule) Validate() error {
	return dara.Validate(s)
}

type GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask struct {
	// The bill ID corresponding to the task. The presence of a bill ID does not indicate that the deduction is complete.
	//
	// example:
	//
	// billing-example
	BillingId *string `json:"billingId,omitempty" xml:"billingId,omitempty"`
	// The billing status of the task, such as PENDING (settlement is not complete) and ENDED (the billing process has ended). This status is returned separately from the task execution status.
	//
	// example:
	//
	// PENDING
	BillingStatus *string `json:"billingStatus,omitempty" xml:"billingStatus,omitempty"`
	// The execution status of the task, such as QUEUED (queued), RUNNING (running), SUCCEEDED (succeeded), and FAILED (failed). Evaluate the build result based on the task status. A successful configuration save does not indicate a successful task.
	//
	// example:
	//
	// QUEUED
	ExecutionStatus *string `json:"executionStatus,omitempty" xml:"executionStatus,omitempty"`
	// The creation time of the task in ISO 8601 format.
	//
	// example:
	//
	// 2026-11-18T09:00:00+00:00
	GmtCreate *string `json:"gmtCreate,omitempty" xml:"gmtCreate,omitempty"`
	// The update time of the task in ISO 8601 format.
	//
	// example:
	//
	// 2026-11-18T09:01:00+00:00
	GmtModified *string `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	// The description of the most recent task error. This value is empty if no errors occurred.
	//
	// example:
	//
	// Task execution failed
	LastError *string `json:"lastError,omitempty" xml:"lastError,omitempty"`
	// The operation type of the smart index task. Valid values: full (full build) and incremental (incremental update).
	//
	// example:
	//
	// full
	Operation *string `json:"operation,omitempty" xml:"operation,omitempty"`
	// The execution progress reported by the task. This value is empty if the task has not yet provided progress.
	//
	// example:
	//
	// 0
	Progress *int64 `json:"progress,omitempty" xml:"progress,omitempty"`
	// The reporting status of the task result, such as pending (waiting to be reported) and not_required (no reporting required).
	//
	// example:
	//
	// pending
	ReportStatus *string `json:"reportStatus,omitempty" xml:"reportStatus,omitempty"`
	// Specifies whether an existing task is reused. The value is false if no task is reused.
	Reused *bool `json:"reused,omitempty" xml:"reused,omitempty"`
	// The business ID of the smart index task.
	//
	// example:
	//
	// 0123456789abcdef0123456789abcdef
	TaskKey *string `json:"taskKey,omitempty" xml:"taskKey,omitempty"`
	// The trigger type of the task. Valid values: manual (manually triggered) and scheduled (triggered by an automatic plan). The build task generated upon initial enabling uses manual.
	//
	// example:
	//
	// manual
	TriggerType *string `json:"triggerType,omitempty" xml:"triggerType,omitempty"`
	// Specifies whether the task usage statistics are complete. This is independent of the task execution status and billing status.
	UsageComplete *bool `json:"usageComplete,omitempty" xml:"usageComplete,omitempty"`
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GetBillingId() *string {
	return s.BillingId
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GetBillingStatus() *string {
	return s.BillingStatus
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GetExecutionStatus() *string {
	return s.ExecutionStatus
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GetLastError() *string {
	return s.LastError
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GetOperation() *string {
	return s.Operation
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GetProgress() *int64 {
	return s.Progress
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GetReportStatus() *string {
	return s.ReportStatus
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GetReused() *bool {
	return s.Reused
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GetTaskKey() *string {
	return s.TaskKey
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GetTriggerType() *string {
	return s.TriggerType
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) GetUsageComplete() *bool {
	return s.UsageComplete
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) SetBillingId(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	s.BillingId = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) SetBillingStatus(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	s.BillingStatus = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) SetExecutionStatus(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	s.ExecutionStatus = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) SetGmtCreate(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	s.GmtCreate = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) SetGmtModified(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	s.GmtModified = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) SetLastError(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	s.LastError = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) SetOperation(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	s.Operation = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) SetProgress(v int64) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	s.Progress = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) SetReportStatus(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	s.ReportStatus = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) SetReused(v bool) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	s.Reused = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) SetTaskKey(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	s.TaskKey = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) SetTriggerType(v string) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	s.TriggerType = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) SetUsageComplete(v bool) *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask {
	s.UsageComplete = &v
	return s
}

func (s *GetKnowledgeBaseSmartIndexConfigurationResponseBodyTask) Validate() error {
	return dara.Validate(s)
}

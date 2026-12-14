// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListTasksResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListTasksResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListTasksResponseBody
	GetRequestId() *string
	SetStatusCounts(v *ListTasksResponseBodyStatusCounts) *ListTasksResponseBody
	GetStatusCounts() *ListTasksResponseBodyStatusCounts
	SetTasks(v []*ListTasksResponseBodyTasks) *ListTasksResponseBody
	GetTasks() []*ListTasksResponseBodyTasks
	SetTotal(v int64) *ListTasksResponseBody
	GetTotal() *int64
}

type ListTasksResponseBody struct {
	// The actual maximum number of records returned per page for this query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor token for the next page. This field is empty if no more results are available.
	//
	// example:
	//
	// eyJpZCI6MTAwfQ
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The summary of task counts by status for tasks that meet the filter conditions.
	StatusCounts *ListTasksResponseBodyStatusCounts `json:"statusCounts,omitempty" xml:"statusCounts,omitempty" type:"Struct"`
	// The list of task details, sorted in descending order of trigger time.
	Tasks []*ListTasksResponseBodyTasks `json:"tasks,omitempty" xml:"tasks,omitempty" type:"Repeated"`
	// The total number of tasks that meet the filter conditions.
	//
	// example:
	//
	// 42
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTasksResponseBody) GoString() string {
	return s.String()
}

func (s *ListTasksResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTasksResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTasksResponseBody) GetStatusCounts() *ListTasksResponseBodyStatusCounts {
	return s.StatusCounts
}

func (s *ListTasksResponseBody) GetTasks() []*ListTasksResponseBodyTasks {
	return s.Tasks
}

func (s *ListTasksResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListTasksResponseBody) SetMaxResults(v int32) *ListTasksResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListTasksResponseBody) SetNextToken(v string) *ListTasksResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListTasksResponseBody) SetRequestId(v string) *ListTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTasksResponseBody) SetStatusCounts(v *ListTasksResponseBodyStatusCounts) *ListTasksResponseBody {
	s.StatusCounts = v
	return s
}

func (s *ListTasksResponseBody) SetTasks(v []*ListTasksResponseBodyTasks) *ListTasksResponseBody {
	s.Tasks = v
	return s
}

func (s *ListTasksResponseBody) SetTotal(v int64) *ListTasksResponseBody {
	s.Total = &v
	return s
}

func (s *ListTasksResponseBody) Validate() error {
	if s.StatusCounts != nil {
		if err := s.StatusCounts.Validate(); err != nil {
			return err
		}
	}
	if s.Tasks != nil {
		for _, item := range s.Tasks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTasksResponseBodyStatusCounts struct {
	// The number of tasks in the canceled status.
	//
	// example:
	//
	// 1
	Cancelled *int64 `json:"cancelled,omitempty" xml:"cancelled,omitempty"`
	// The number of tasks in the completed status.
	//
	// example:
	//
	// 35
	Completed *int64 `json:"completed,omitempty" xml:"completed,omitempty"`
	// The number of tasks in the failed status.
	//
	// example:
	//
	// 2
	Failed *int64 `json:"failed,omitempty" xml:"failed,omitempty"`
	// The number of tasks in the ready status.
	//
	// example:
	//
	// 2
	Ready *int64 `json:"ready,omitempty" xml:"ready,omitempty"`
	// The number of tasks in the running status.
	//
	// example:
	//
	// 1
	Running *int64 `json:"running,omitempty" xml:"running,omitempty"`
	// The number of tasks in the suspended status.
	//
	// example:
	//
	// 1
	Suspended *int64 `json:"suspended,omitempty" xml:"suspended,omitempty"`
	// The number of tasks in the timeout status.
	//
	// example:
	//
	// 0
	Timeout *int64 `json:"timeout,omitempty" xml:"timeout,omitempty"`
}

func (s ListTasksResponseBodyStatusCounts) String() string {
	return dara.Prettify(s)
}

func (s ListTasksResponseBodyStatusCounts) GoString() string {
	return s.String()
}

func (s *ListTasksResponseBodyStatusCounts) GetCancelled() *int64 {
	return s.Cancelled
}

func (s *ListTasksResponseBodyStatusCounts) GetCompleted() *int64 {
	return s.Completed
}

func (s *ListTasksResponseBodyStatusCounts) GetFailed() *int64 {
	return s.Failed
}

func (s *ListTasksResponseBodyStatusCounts) GetReady() *int64 {
	return s.Ready
}

func (s *ListTasksResponseBodyStatusCounts) GetRunning() *int64 {
	return s.Running
}

func (s *ListTasksResponseBodyStatusCounts) GetSuspended() *int64 {
	return s.Suspended
}

func (s *ListTasksResponseBodyStatusCounts) GetTimeout() *int64 {
	return s.Timeout
}

func (s *ListTasksResponseBodyStatusCounts) SetCancelled(v int64) *ListTasksResponseBodyStatusCounts {
	s.Cancelled = &v
	return s
}

func (s *ListTasksResponseBodyStatusCounts) SetCompleted(v int64) *ListTasksResponseBodyStatusCounts {
	s.Completed = &v
	return s
}

func (s *ListTasksResponseBodyStatusCounts) SetFailed(v int64) *ListTasksResponseBodyStatusCounts {
	s.Failed = &v
	return s
}

func (s *ListTasksResponseBodyStatusCounts) SetReady(v int64) *ListTasksResponseBodyStatusCounts {
	s.Ready = &v
	return s
}

func (s *ListTasksResponseBodyStatusCounts) SetRunning(v int64) *ListTasksResponseBodyStatusCounts {
	s.Running = &v
	return s
}

func (s *ListTasksResponseBodyStatusCounts) SetSuspended(v int64) *ListTasksResponseBodyStatusCounts {
	s.Suspended = &v
	return s
}

func (s *ListTasksResponseBodyStatusCounts) SetTimeout(v int64) *ListTasksResponseBodyStatusCounts {
	s.Timeout = &v
	return s
}

func (s *ListTasksResponseBodyStatusCounts) Validate() error {
	return dara.Validate(s)
}

type ListTasksResponseBodyTasks struct {
	// The list of artifacts produced by the task, in JSON array string format. Each item contains fields such as path and kind. This field is an empty string or an empty array if no artifacts are produced.
	//
	// example:
	//
	// [{"path":"missions/daily-ops-mission/artifacts/report.md","kind":"add"}]
	Artifacts *string `json:"artifacts,omitempty" xml:"artifacts,omitempty"`
	// The ID of the blueprint that triggered the task.
	//
	// example:
	//
	// cron-daily-check
	BlueprintId *string `json:"blueprintId,omitempty" xml:"blueprintId,omitempty"`
	// The type of the blueprint that triggered the task. Valid values:
	//
	// - cron: Scheduled trigger.
	//
	// - calendar: Calendar trigger.
	//
	// - event: Event trigger.
	//
	// example:
	//
	// cron
	BlueprintType *string `json:"blueprintType,omitempty" xml:"blueprintType,omitempty"`
	// The time when the task finished execution, in ISO 8601 UTC format (YYYY-MM-DDTHH:mm:ssZ). This field is empty if the task has not finished.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-06-01T08:02:15Z
	EndTime *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The error message when the task fails or encounters an exception. This field is empty if the task succeeds.
	//
	// example:
	//
	// Execution timed out
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The name of the mission to which the task belongs.
	//
	// example:
	//
	// daily-ops-mission
	MissionName *string `json:"missionName,omitempty" xml:"missionName,omitempty"`
	// The ID of the region where the task is executed.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The time when the task started execution, in ISO 8601 UTC format (YYYY-MM-DDTHH:mm:ssZ). This field is empty if the task has not started.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-06-01T08:00:02Z
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The current status of the task. Valid values:
	//
	// - ready: Pending.
	//
	// - running: Running.
	//
	// - completed: Completed.
	//
	// - failed: Failed.
	//
	// - cancelled: Canceled.
	//
	// - timeout: Timed out.
	//
	// - suspended: Suspended.
	//
	// example:
	//
	// completed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The unique identifier of the task.
	//
	// example:
	//
	// v1_a1b2c3d4e5f678901234567890ab
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The ID of the thread associated with the task.
	//
	// example:
	//
	// thread-1a2b3c4d5e6f
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
	// The title of the task.
	//
	// example:
	//
	// Daily inspection report
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The time when the task was triggered, in ISO 8601 UTC format (YYYY-MM-DDTHH:mm:ssZ).
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-06-01T08:00:00Z
	TriggerTime *string `json:"triggerTime,omitempty" xml:"triggerTime,omitempty"`
}

func (s ListTasksResponseBodyTasks) String() string {
	return dara.Prettify(s)
}

func (s ListTasksResponseBodyTasks) GoString() string {
	return s.String()
}

func (s *ListTasksResponseBodyTasks) GetArtifacts() *string {
	return s.Artifacts
}

func (s *ListTasksResponseBodyTasks) GetBlueprintId() *string {
	return s.BlueprintId
}

func (s *ListTasksResponseBodyTasks) GetBlueprintType() *string {
	return s.BlueprintType
}

func (s *ListTasksResponseBodyTasks) GetEndTime() *string {
	return s.EndTime
}

func (s *ListTasksResponseBodyTasks) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListTasksResponseBodyTasks) GetMissionName() *string {
	return s.MissionName
}

func (s *ListTasksResponseBodyTasks) GetRegion() *string {
	return s.Region
}

func (s *ListTasksResponseBodyTasks) GetStartTime() *string {
	return s.StartTime
}

func (s *ListTasksResponseBodyTasks) GetStatus() *string {
	return s.Status
}

func (s *ListTasksResponseBodyTasks) GetTaskId() *string {
	return s.TaskId
}

func (s *ListTasksResponseBodyTasks) GetThreadId() *string {
	return s.ThreadId
}

func (s *ListTasksResponseBodyTasks) GetTitle() *string {
	return s.Title
}

func (s *ListTasksResponseBodyTasks) GetTriggerTime() *string {
	return s.TriggerTime
}

func (s *ListTasksResponseBodyTasks) SetArtifacts(v string) *ListTasksResponseBodyTasks {
	s.Artifacts = &v
	return s
}

func (s *ListTasksResponseBodyTasks) SetBlueprintId(v string) *ListTasksResponseBodyTasks {
	s.BlueprintId = &v
	return s
}

func (s *ListTasksResponseBodyTasks) SetBlueprintType(v string) *ListTasksResponseBodyTasks {
	s.BlueprintType = &v
	return s
}

func (s *ListTasksResponseBodyTasks) SetEndTime(v string) *ListTasksResponseBodyTasks {
	s.EndTime = &v
	return s
}

func (s *ListTasksResponseBodyTasks) SetErrorMessage(v string) *ListTasksResponseBodyTasks {
	s.ErrorMessage = &v
	return s
}

func (s *ListTasksResponseBodyTasks) SetMissionName(v string) *ListTasksResponseBodyTasks {
	s.MissionName = &v
	return s
}

func (s *ListTasksResponseBodyTasks) SetRegion(v string) *ListTasksResponseBodyTasks {
	s.Region = &v
	return s
}

func (s *ListTasksResponseBodyTasks) SetStartTime(v string) *ListTasksResponseBodyTasks {
	s.StartTime = &v
	return s
}

func (s *ListTasksResponseBodyTasks) SetStatus(v string) *ListTasksResponseBodyTasks {
	s.Status = &v
	return s
}

func (s *ListTasksResponseBodyTasks) SetTaskId(v string) *ListTasksResponseBodyTasks {
	s.TaskId = &v
	return s
}

func (s *ListTasksResponseBodyTasks) SetThreadId(v string) *ListTasksResponseBodyTasks {
	s.ThreadId = &v
	return s
}

func (s *ListTasksResponseBodyTasks) SetTitle(v string) *ListTasksResponseBodyTasks {
	s.Title = &v
	return s
}

func (s *ListTasksResponseBodyTasks) SetTriggerTime(v string) *ListTasksResponseBodyTasks {
	s.TriggerTime = &v
	return s
}

func (s *ListTasksResponseBodyTasks) Validate() error {
	return dara.Validate(s)
}

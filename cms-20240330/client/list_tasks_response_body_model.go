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
	// The maximum number of tasks returned per page in the current query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. An empty string indicates that no more pages are available. To query the next page, pass this value as is to the nextToken parameter in the request.
	//
	// example:
	//
	// cmF3LW90cy1uZXh0LXRva2Vu
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The ID of the API request, which is used to locate the request.
	//
	// example:
	//
	// test-request-id
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The number of tasks that match the filter conditions, counted by status, covering all pages of the matched results.
	StatusCounts *ListTasksResponseBodyStatusCounts `json:"statusCounts,omitempty" xml:"statusCounts,omitempty" type:"Struct"`
	// The list of execution tasks on the current page, sorted by trigger time in descending order.
	Tasks []*ListTasksResponseBodyTasks `json:"tasks,omitempty" xml:"tasks,omitempty" type:"Repeated"`
	// The total number of tasks that meet the filter conditions, covering all pages of the matched results.
	//
	// example:
	//
	// 25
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
	// The number of tasks that match the filter conditions and are in the cancelled status.
	//
	// example:
	//
	// 0
	Cancelled *int64 `json:"cancelled,omitempty" xml:"cancelled,omitempty"`
	// The number of tasks that match the filter conditions and are in the completed status.
	//
	// example:
	//
	// 0
	Completed *int64 `json:"completed,omitempty" xml:"completed,omitempty"`
	// The number of tasks that match the filter conditions and are in the failed status.
	//
	// example:
	//
	// 25
	Failed *int64 `json:"failed,omitempty" xml:"failed,omitempty"`
	// The number of tasks that match the filter conditions and are in the ready status.
	//
	// example:
	//
	// 0
	Ready *int64 `json:"ready,omitempty" xml:"ready,omitempty"`
	// The number of tasks that match the filter conditions and are in the running status.
	//
	// example:
	//
	// 0
	Running *int64 `json:"running,omitempty" xml:"running,omitempty"`
	// The number of tasks that match the filter conditions and are in the suspended status.
	//
	// example:
	//
	// 0
	Suspended *int64 `json:"suspended,omitempty" xml:"suspended,omitempty"`
	// The number of tasks that match the filter conditions and are in the timeout status.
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
	// The artifact information of the task, returned as a string.
	//
	// example:
	//
	// []
	Artifacts *string `json:"artifacts,omitempty" xml:"artifacts,omitempty"`
	// The ID of the blueprint corresponding to the task.
	//
	// example:
	//
	// ca
	BlueprintId *string `json:"blueprintId,omitempty" xml:"blueprintId,omitempty"`
	// The type of the blueprint corresponding to the task. Valid values: `cron` (Cron scheduling), `calendar` (calendar scheduling), and `event` (event triggering).
	//
	// example:
	//
	// calendar
	BlueprintType *string `json:"blueprintType,omitempty" xml:"blueprintType,omitempty"`
	// The time when the task finished execution, in ISO 8601 format.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-01-20T01:02:10Z
	EndTime *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The execution error message of the task.
	//
	// example:
	//
	// Task execution failed
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The name of the mission to which the task belongs.
	//
	// example:
	//
	// test-mission
	MissionName *string `json:"missionName,omitempty" xml:"missionName,omitempty"`
	// The region ID in the task record.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The time when the task started execution, in ISO 8601 format.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-01-20T01:00:05Z
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The current status of the task. Common values include `ready` (pending), `running` (running), `completed` (completed), `failed` (failed), `cancelled` (cancelled), `timeout` (timed out), and `suspended` (suspended).
	//
	// example:
	//
	// failed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The ID of the execution task, which is used to identify the task.
	//
	// example:
	//
	// q7_3m18p04b62957nr3180d462hcv9k
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The ID of the session associated with the task.
	//
	// example:
	//
	// thread-t951g0-2lh8stq6
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
	// The title of the task.
	//
	// example:
	//
	// Daily health check
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The time when the task was triggered, returned in ISO 8601 format in UTC.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-01-20T01:00:00Z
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

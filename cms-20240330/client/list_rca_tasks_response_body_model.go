// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRcaTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListRcaTasksResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListRcaTasksResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListRcaTasksResponseBody
	GetRequestId() *string
	SetTaskList(v []*ListRcaTasksResponseBodyTaskList) *ListRcaTasksResponseBody
	GetTaskList() []*ListRcaTasksResponseBodyTaskList
	SetTotal(v int64) *ListRcaTasksResponseBody
	GetTotal() *int64
}

type ListRcaTasksResponseBody struct {
	// The maxResults Settings value returned for the current paged query when paging is used. If you query a single node by taskId, 1 is returned.
	//
	// example:
	//
	// 2
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor for the next page. If a value is returned, pass it as the nextToken parameter in the next request.
	//
	// example:
	//
	// cmNhLXBhZ2UtMi1zYW1wbGU=
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 3FA85F64-5717-4562-B3FC-2C963F66AFA6
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of root cause analysis tasks returned in the current query. Each element represents a task.
	TaskList []*ListRcaTasksResponseBodyTaskList `json:"taskList,omitempty" xml:"taskList,omitempty" type:"Repeated"`
	// The total number of tasks that meet the query conditions. If you query a task by taskId and the task is found, the value 1 is returned.
	//
	// example:
	//
	// 3
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListRcaTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListRcaTasksResponseBody) GoString() string {
	return s.String()
}

func (s *ListRcaTasksResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListRcaTasksResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListRcaTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListRcaTasksResponseBody) GetTaskList() []*ListRcaTasksResponseBodyTaskList {
	return s.TaskList
}

func (s *ListRcaTasksResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListRcaTasksResponseBody) SetMaxResults(v int32) *ListRcaTasksResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListRcaTasksResponseBody) SetNextToken(v string) *ListRcaTasksResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListRcaTasksResponseBody) SetRequestId(v string) *ListRcaTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListRcaTasksResponseBody) SetTaskList(v []*ListRcaTasksResponseBodyTaskList) *ListRcaTasksResponseBody {
	s.TaskList = v
	return s
}

func (s *ListRcaTasksResponseBody) SetTotal(v int64) *ListRcaTasksResponseBody {
	s.Total = &v
	return s
}

func (s *ListRcaTasksResponseBody) Validate() error {
	if s.TaskList != nil {
		for _, item := range s.TaskList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListRcaTasksResponseBodyTaskList struct {
	// The alert identifier associated with the task that is directly triggered by an alert. The format is alert rule ID:alert flow ID. This field is empty in incident scenarios.
	//
	// example:
	//
	// 71f046c8-5e2b-4d93-8a1c-c457957a8f0c:6a9c1ce2d8f54a83b073e9d44f
	AlertId *string `json:"alertId,omitempty" xml:"alertId,omitempty"`
	// The summary of the root cause analysis results, returned as a JSON string. The hasDiagnosisReport field indicates whether a diagnostic report is included. The notificationContent field is returned when text is available, and the content is the diagnostic report or analysis text.
	//
	// example:
	//
	// {"version":1,"hasDiagnosisReport":false,"notificationContent":"Alert context check completed."}
	AnalysisResult *string `json:"analysisResult,omitempty" xml:"analysisResult,omitempty"`
	// The name of the digital employee that executes the root cause analysis task.
	//
	// example:
	//
	// apsara-ops
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The error message recorded when the root cause analysis task fails.
	//
	// example:
	//
	// RCA analysis timed out: The task ran for 21 minutes, exceeding the maximum duration of 20 minutes. Try analyzing again
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The incident identifier associated with the task. For tasks directly triggered by alerts, the associated identifier is in the format of alert-<alert rule ID>:<alert flow ID>.
	//
	// example:
	//
	// alert-71f046c8-5e2b-4d93-8a1c-c457957a8f0c:6a9c1ce2d8f54a83b073e9d44f
	IncidentUuid *string `json:"incidentUuid,omitempty" xml:"incidentUuid,omitempty"`
	// The region ID of the root cause analysis task.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The status of the root cause analysis task. Valid values:
	//
	// - pending: The task is pending.
	//
	// - analyzing: The task is being analyzed.
	//
	// - completed: The task is completed.
	//
	// - failed: The task failed.
	//
	// example:
	//
	// failed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The ID of the root cause analysis task. You can use this value as the taskId request parameter to query the task.
	//
	// example:
	//
	// 8c61dd4f-3a27-4d54-b2a7-329b33d2617c
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The ID of the session used by the digital employee to perform root cause analysis.
	//
	// example:
	//
	// thread-ab12cd-e3f45a6b7c8d9
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
	// The time when the task was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1797559200000
	Time *int64 `json:"time,omitempty" xml:"time,omitempty"`
	// The trigger method of the task. Valid values:
	//
	// - manual: The task is manually triggered.
	//
	// - auto: The task is automatically triggered.
	//
	// example:
	//
	// auto
	TriggerSource *string `json:"triggerSource,omitempty" xml:"triggerSource,omitempty"`
	// The name of the workspace to which the root cause analysis task belongs.
	//
	// example:
	//
	// test-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListRcaTasksResponseBodyTaskList) String() string {
	return dara.Prettify(s)
}

func (s ListRcaTasksResponseBodyTaskList) GoString() string {
	return s.String()
}

func (s *ListRcaTasksResponseBodyTaskList) GetAlertId() *string {
	return s.AlertId
}

func (s *ListRcaTasksResponseBodyTaskList) GetAnalysisResult() *string {
	return s.AnalysisResult
}

func (s *ListRcaTasksResponseBodyTaskList) GetDigitalEmployeeName() *string {
	return s.DigitalEmployeeName
}

func (s *ListRcaTasksResponseBodyTaskList) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListRcaTasksResponseBodyTaskList) GetIncidentUuid() *string {
	return s.IncidentUuid
}

func (s *ListRcaTasksResponseBodyTaskList) GetRegionId() *string {
	return s.RegionId
}

func (s *ListRcaTasksResponseBodyTaskList) GetStatus() *string {
	return s.Status
}

func (s *ListRcaTasksResponseBodyTaskList) GetTaskId() *string {
	return s.TaskId
}

func (s *ListRcaTasksResponseBodyTaskList) GetThreadId() *string {
	return s.ThreadId
}

func (s *ListRcaTasksResponseBodyTaskList) GetTime() *int64 {
	return s.Time
}

func (s *ListRcaTasksResponseBodyTaskList) GetTriggerSource() *string {
	return s.TriggerSource
}

func (s *ListRcaTasksResponseBodyTaskList) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListRcaTasksResponseBodyTaskList) SetAlertId(v string) *ListRcaTasksResponseBodyTaskList {
	s.AlertId = &v
	return s
}

func (s *ListRcaTasksResponseBodyTaskList) SetAnalysisResult(v string) *ListRcaTasksResponseBodyTaskList {
	s.AnalysisResult = &v
	return s
}

func (s *ListRcaTasksResponseBodyTaskList) SetDigitalEmployeeName(v string) *ListRcaTasksResponseBodyTaskList {
	s.DigitalEmployeeName = &v
	return s
}

func (s *ListRcaTasksResponseBodyTaskList) SetErrorMessage(v string) *ListRcaTasksResponseBodyTaskList {
	s.ErrorMessage = &v
	return s
}

func (s *ListRcaTasksResponseBodyTaskList) SetIncidentUuid(v string) *ListRcaTasksResponseBodyTaskList {
	s.IncidentUuid = &v
	return s
}

func (s *ListRcaTasksResponseBodyTaskList) SetRegionId(v string) *ListRcaTasksResponseBodyTaskList {
	s.RegionId = &v
	return s
}

func (s *ListRcaTasksResponseBodyTaskList) SetStatus(v string) *ListRcaTasksResponseBodyTaskList {
	s.Status = &v
	return s
}

func (s *ListRcaTasksResponseBodyTaskList) SetTaskId(v string) *ListRcaTasksResponseBodyTaskList {
	s.TaskId = &v
	return s
}

func (s *ListRcaTasksResponseBodyTaskList) SetThreadId(v string) *ListRcaTasksResponseBodyTaskList {
	s.ThreadId = &v
	return s
}

func (s *ListRcaTasksResponseBodyTaskList) SetTime(v int64) *ListRcaTasksResponseBodyTaskList {
	s.Time = &v
	return s
}

func (s *ListRcaTasksResponseBodyTaskList) SetTriggerSource(v string) *ListRcaTasksResponseBodyTaskList {
	s.TriggerSource = &v
	return s
}

func (s *ListRcaTasksResponseBodyTaskList) SetWorkspace(v string) *ListRcaTasksResponseBodyTaskList {
	s.Workspace = &v
	return s
}

func (s *ListRcaTasksResponseBodyTaskList) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionScanExecutionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListSessionScanExecutionsResponseBody
	GetCode() *string
	SetItems(v []*ListSessionScanExecutionsResponseBodyItems) *ListSessionScanExecutionsResponseBody
	GetItems() []*ListSessionScanExecutionsResponseBodyItems
	SetMessage(v string) *ListSessionScanExecutionsResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *ListSessionScanExecutionsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListSessionScanExecutionsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListSessionScanExecutionsResponseBody
	GetRequestId() *string
	SetTotal(v int32) *ListSessionScanExecutionsResponseBody
	GetTotal() *int32
}

type ListSessionScanExecutionsResponseBody struct {
	// The business status code. A value of 200 indicates success. If the request fails, a backend error code such as ERR.	- or InvalidParameter.	- is returned.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The list of execution records.
	//
	// example:
	//
	// [{"taskKey":"SCAN-20261214-0123456789ab","name":"Weekly feedback analysis","analysisType":"CUSTOM_ANALYSIS","scenario":"FEEDBACK","status":"SUCCESS"}]
	Items []*ListSessionScanExecutionsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The error message. This parameter is empty if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of records that are visible based on the current permissions and filter conditions.
	//
	// example:
	//
	// 1
	Total *int32 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListSessionScanExecutionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanExecutionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListSessionScanExecutionsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListSessionScanExecutionsResponseBody) GetItems() []*ListSessionScanExecutionsResponseBodyItems {
	return s.Items
}

func (s *ListSessionScanExecutionsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListSessionScanExecutionsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListSessionScanExecutionsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSessionScanExecutionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSessionScanExecutionsResponseBody) GetTotal() *int32 {
	return s.Total
}

func (s *ListSessionScanExecutionsResponseBody) SetCode(v string) *ListSessionScanExecutionsResponseBody {
	s.Code = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBody) SetItems(v []*ListSessionScanExecutionsResponseBodyItems) *ListSessionScanExecutionsResponseBody {
	s.Items = v
	return s
}

func (s *ListSessionScanExecutionsResponseBody) SetMessage(v string) *ListSessionScanExecutionsResponseBody {
	s.Message = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBody) SetPageNumber(v int32) *ListSessionScanExecutionsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBody) SetPageSize(v int32) *ListSessionScanExecutionsResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBody) SetRequestId(v string) *ListSessionScanExecutionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBody) SetTotal(v int32) *ListSessionScanExecutionsResponseBody {
	s.Total = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSessionScanExecutionsResponseBodyItems struct {
	// The analysis type. Valid values: SEMANTIC for semantic optimization, and CUSTOM_ANALYSIS for custom analysis.
	//
	// example:
	//
	// CUSTOM_ANALYSIS
	AnalysisType *string `json:"analysisType,omitempty" xml:"analysisType,omitempty"`
	// The time when the record was created. The time is displayed in UTC.
	//
	// example:
	//
	// 2026-12-14T01:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The task definition ID, which is returned by the create operation or the task list. The value is a string representing a positive integer.
	//
	// example:
	//
	// 1024
	DefinitionId *string `json:"definitionId,omitempty" xml:"definitionId,omitempty"`
	// The scheduling and delivery status. This status changes asynchronously after the task is accepted.
	//
	// example:
	//
	// SUBMITTED
	DispatchStatus *string `json:"dispatchStatus,omitempty" xml:"dispatchStatus,omitempty"`
	// The execution end time. The time is displayed in UTC. This parameter is empty if the task has not ended.
	//
	// example:
	//
	// 2026-12-14T01:01:00Z
	EndedAt *string `json:"endedAt,omitempty" xml:"endedAt,omitempty"`
	// The execution mode. Valid values: MANUAL for manual execution, and SCHEDULED for scheduled execution.
	//
	// example:
	//
	// MANUAL
	ExecutionMode *string `json:"executionMode,omitempty" xml:"executionMode,omitempty"`
	// The task name. The name must be 1 to 30 characters in length after leading and trailing spaces are removed.
	//
	// example:
	//
	// Weekly feedback analysis
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The analysis scenario. Valid values: GENERAL for general analysis (default), FEEDBACK for like and dislike analysis, and CREDIT for actual deduction analysis.
	//
	// example:
	//
	// FEEDBACK
	Scenario *string `json:"scenario,omitempty" xml:"scenario,omitempty"`
	// The actual start time. The time is displayed in UTC. This parameter is empty if the task has not started.
	//
	// example:
	//
	// 2026-12-14T01:00:01Z
	StartedAt *string `json:"startedAt,omitempty" xml:"startedAt,omitempty"`
	// The scan status. Valid values: QUEUED for queued, RUNNING for running, SUCCESS for successful, FAILED for failed, and CANCELLED for canceled.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The execution ID of a scan. This ID is returned by the run operation or the execution record list.
	//
	// example:
	//
	// SCAN-20261214-0123456789ab
	TaskKey *string `json:"taskKey,omitempty" xml:"taskKey,omitempty"`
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

func (s ListSessionScanExecutionsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanExecutionsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetAnalysisType() *string {
	return s.AnalysisType
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetDefinitionId() *string {
	return s.DefinitionId
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetDispatchStatus() *string {
	return s.DispatchStatus
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetEndedAt() *string {
	return s.EndedAt
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetExecutionMode() *string {
	return s.ExecutionMode
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetScenario() *string {
	return s.Scenario
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetStartedAt() *string {
	return s.StartedAt
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetStatus() *string {
	return s.Status
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetTaskKey() *string {
	return s.TaskKey
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetTriggerType() *string {
	return s.TriggerType
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetWindowEnd() *string {
	return s.WindowEnd
}

func (s *ListSessionScanExecutionsResponseBodyItems) GetWindowStart() *string {
	return s.WindowStart
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetAnalysisType(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.AnalysisType = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetCreatedAt(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.CreatedAt = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetDefinitionId(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.DefinitionId = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetDispatchStatus(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.DispatchStatus = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetEndedAt(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.EndedAt = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetExecutionMode(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.ExecutionMode = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetName(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.Name = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetScenario(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.Scenario = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetStartedAt(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.StartedAt = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetStatus(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.Status = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetTaskKey(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.TaskKey = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetTriggerType(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.TriggerType = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetWindowEnd(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.WindowEnd = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) SetWindowStart(v string) *ListSessionScanExecutionsResponseBodyItems {
	s.WindowStart = &v
	return s
}

func (s *ListSessionScanExecutionsResponseBodyItems) Validate() error {
	return dara.Validate(s)
}

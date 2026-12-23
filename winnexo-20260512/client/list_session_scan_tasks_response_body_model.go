// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionScanTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListSessionScanTasksResponseBody
	GetCode() *string
	SetItems(v []*ListSessionScanTasksResponseBodyItems) *ListSessionScanTasksResponseBody
	GetItems() []*ListSessionScanTasksResponseBodyItems
	SetMessage(v string) *ListSessionScanTasksResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *ListSessionScanTasksResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListSessionScanTasksResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListSessionScanTasksResponseBody
	GetRequestId() *string
	SetTotal(v int32) *ListSessionScanTasksResponseBody
	GetTotal() *int32
}

type ListSessionScanTasksResponseBody struct {
	// The business status code. A value of 200 indicates success. A backend error code such as ERR.	- or InvalidParameter.	- indicates failure.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The list of session scan tasks.
	//
	// example:
	//
	// [{"definitionId":"1024","name":"Weekly Feedback Analysis","analysisType":"CUSTOM_ANALYSIS","scenario":"FEEDBACK","executionMode":"MANUAL","version":1,"scheduleEnabled":false}]
	Items []*ListSessionScanTasksResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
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
	// The total number of records visible based on the current permissions and filter conditions.
	//
	// example:
	//
	// 1
	Total *int32 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListSessionScanTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanTasksResponseBody) GoString() string {
	return s.String()
}

func (s *ListSessionScanTasksResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListSessionScanTasksResponseBody) GetItems() []*ListSessionScanTasksResponseBodyItems {
	return s.Items
}

func (s *ListSessionScanTasksResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListSessionScanTasksResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListSessionScanTasksResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSessionScanTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSessionScanTasksResponseBody) GetTotal() *int32 {
	return s.Total
}

func (s *ListSessionScanTasksResponseBody) SetCode(v string) *ListSessionScanTasksResponseBody {
	s.Code = &v
	return s
}

func (s *ListSessionScanTasksResponseBody) SetItems(v []*ListSessionScanTasksResponseBodyItems) *ListSessionScanTasksResponseBody {
	s.Items = v
	return s
}

func (s *ListSessionScanTasksResponseBody) SetMessage(v string) *ListSessionScanTasksResponseBody {
	s.Message = &v
	return s
}

func (s *ListSessionScanTasksResponseBody) SetPageNumber(v int32) *ListSessionScanTasksResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListSessionScanTasksResponseBody) SetPageSize(v int32) *ListSessionScanTasksResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListSessionScanTasksResponseBody) SetRequestId(v string) *ListSessionScanTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSessionScanTasksResponseBody) SetTotal(v int32) *ListSessionScanTasksResponseBody {
	s.Total = &v
	return s
}

func (s *ListSessionScanTasksResponseBody) Validate() error {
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

type ListSessionScanTasksResponseBodyItems struct {
	// The analysis type. Valid values:
	//
	// - SEMANTIC: semantic optimization.
	//
	// - CUSTOM_ANALYSIS: custom analysis.
	//
	// example:
	//
	// CUSTOM_ANALYSIS
	AnalysisType *string `json:"analysisType,omitempty" xml:"analysisType,omitempty"`
	// The task definition ID, which is returned when a task is created or listed. The value is a string representing a positive integer.
	//
	// example:
	//
	// 1024
	DefinitionId *string `json:"definitionId,omitempty" xml:"definitionId,omitempty"`
	// The execution mode. Valid values:
	//
	// - MANUAL: manual.
	//
	// - SCHEDULED: scheduled.
	//
	// example:
	//
	// MANUAL
	ExecutionMode *string `json:"executionMode,omitempty" xml:"executionMode,omitempty"`
	// The task name. The length is 1 to 30 characters after leading and trailing spaces are removed.
	//
	// example:
	//
	// Weekly Feedback Analysis
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The next scheduled execution time. The time is displayed in UTC. This parameter is empty if the scheduled plan is disabled.
	//
	// example:
	//
	// 2026-12-21T01:00:00Z
	NextRunAt *string `json:"nextRunAt,omitempty" xml:"nextRunAt,omitempty"`
	// The analysis scenario. Valid values:
	//
	// - GENERAL: general analysis. This is the default value.
	//
	// - FEEDBACK: thumbs-up and thumbs-down analysis.
	//
	// - CREDIT: actual deduction analysis.
	//
	// example:
	//
	// FEEDBACK
	Scenario *string `json:"scenario,omitempty" xml:"scenario,omitempty"`
	// Indicates whether the scheduled plan is enabled. If disabled, scheduled execution is not triggered.
	//
	// example:
	//
	// false
	ScheduleEnabled *bool `json:"scheduleEnabled,omitempty" xml:"scheduleEnabled,omitempty"`
	// The time when the configuration was last updated. The time is displayed in UTC.
	//
	// example:
	//
	// 2026-12-14T01:00:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The current task version. Specify the version number returned by the latest query when you update the task.
	//
	// example:
	//
	// 1
	Version *int32 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s ListSessionScanTasksResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanTasksResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListSessionScanTasksResponseBodyItems) GetAnalysisType() *string {
	return s.AnalysisType
}

func (s *ListSessionScanTasksResponseBodyItems) GetDefinitionId() *string {
	return s.DefinitionId
}

func (s *ListSessionScanTasksResponseBodyItems) GetExecutionMode() *string {
	return s.ExecutionMode
}

func (s *ListSessionScanTasksResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *ListSessionScanTasksResponseBodyItems) GetNextRunAt() *string {
	return s.NextRunAt
}

func (s *ListSessionScanTasksResponseBodyItems) GetScenario() *string {
	return s.Scenario
}

func (s *ListSessionScanTasksResponseBodyItems) GetScheduleEnabled() *bool {
	return s.ScheduleEnabled
}

func (s *ListSessionScanTasksResponseBodyItems) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListSessionScanTasksResponseBodyItems) GetVersion() *int32 {
	return s.Version
}

func (s *ListSessionScanTasksResponseBodyItems) SetAnalysisType(v string) *ListSessionScanTasksResponseBodyItems {
	s.AnalysisType = &v
	return s
}

func (s *ListSessionScanTasksResponseBodyItems) SetDefinitionId(v string) *ListSessionScanTasksResponseBodyItems {
	s.DefinitionId = &v
	return s
}

func (s *ListSessionScanTasksResponseBodyItems) SetExecutionMode(v string) *ListSessionScanTasksResponseBodyItems {
	s.ExecutionMode = &v
	return s
}

func (s *ListSessionScanTasksResponseBodyItems) SetName(v string) *ListSessionScanTasksResponseBodyItems {
	s.Name = &v
	return s
}

func (s *ListSessionScanTasksResponseBodyItems) SetNextRunAt(v string) *ListSessionScanTasksResponseBodyItems {
	s.NextRunAt = &v
	return s
}

func (s *ListSessionScanTasksResponseBodyItems) SetScenario(v string) *ListSessionScanTasksResponseBodyItems {
	s.Scenario = &v
	return s
}

func (s *ListSessionScanTasksResponseBodyItems) SetScheduleEnabled(v bool) *ListSessionScanTasksResponseBodyItems {
	s.ScheduleEnabled = &v
	return s
}

func (s *ListSessionScanTasksResponseBodyItems) SetUpdatedAt(v string) *ListSessionScanTasksResponseBodyItems {
	s.UpdatedAt = &v
	return s
}

func (s *ListSessionScanTasksResponseBodyItems) SetVersion(v int32) *ListSessionScanTasksResponseBodyItems {
	s.Version = &v
	return s
}

func (s *ListSessionScanTasksResponseBodyItems) Validate() error {
	return dara.Validate(s)
}

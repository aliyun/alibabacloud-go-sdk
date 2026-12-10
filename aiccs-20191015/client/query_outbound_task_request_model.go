// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryOutboundTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAni(v string) *QueryOutboundTaskRequest
	GetAni() *string
	SetCurrentPage(v int32) *QueryOutboundTaskRequest
	GetCurrentPage() *int32
	SetDepartmentId(v string) *QueryOutboundTaskRequest
	GetDepartmentId() *string
	SetEndDate(v string) *QueryOutboundTaskRequest
	GetEndDate() *string
	SetEndTime(v string) *QueryOutboundTaskRequest
	GetEndTime() *string
	SetGroupName(v string) *QueryOutboundTaskRequest
	GetGroupName() *string
	SetInstanceId(v string) *QueryOutboundTaskRequest
	GetInstanceId() *string
	SetPageSize(v int32) *QueryOutboundTaskRequest
	GetPageSize() *int32
	SetSkillGroup(v int64) *QueryOutboundTaskRequest
	GetSkillGroup() *int64
	SetStartDate(v string) *QueryOutboundTaskRequest
	GetStartDate() *string
	SetStartTime(v string) *QueryOutboundTaskRequest
	GetStartTime() *string
	SetStatus(v string) *QueryOutboundTaskRequest
	GetStatus() *string
	SetTaskId(v int64) *QueryOutboundTaskRequest
	GetTaskId() *int64
	SetTaskName(v string) *QueryOutboundTaskRequest
	GetTaskName() *string
	SetTaskType(v int32) *QueryOutboundTaskRequest
	GetTaskType() *int32
}

type QueryOutboundTaskRequest struct {
	// The caller number.
	//
	// example:
	//
	// 130****0000
	Ani *string `json:"Ani,omitempty" xml:"Ani,omitempty"`
	// The current page number. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The department ID.
	//
	// example:
	//
	// 123
	DepartmentId *string `json:"DepartmentId,omitempty" xml:"DepartmentId,omitempty"`
	// The end date of task execution. The maximum time span between the start time and the end time is 7 days.
	//
	// example:
	//
	// 2020-08-09
	EndDate *string `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// The end time of task execution.
	//
	// example:
	//
	// 23:00:00
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The skill group name.
	//
	// example:
	//
	// Test skill group
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
	// The AICCS instance ID. You can obtain it from the Artificial Intelligence Cloud Call Service console.
	//
	// This parameter is required.
	//
	// example:
	//
	// ccc_xp_pre***
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The number of entries per page. Default value: **20**.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The skill group ID.
	//
	// example:
	//
	// 123456
	SkillGroup *int64 `json:"SkillGroup,omitempty" xml:"SkillGroup,omitempty"`
	// The start date of task execution. The maximum time span between the start time and the end time is 7 days.
	//
	// example:
	//
	// 2020-08-08
	StartDate *string `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
	// The start time of task execution.
	//
	// example:
	//
	// 09:09:09
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The task status. Valid values:
	//
	// - **1**: not started
	//
	// - **2**: running
	//
	// - **3**: paused
	//
	// - **4**: expired
	//
	// - **5**: completed
	//
	// - **6**: deleted
	//
	// example:
	//
	// 5
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 120001
	TaskId *int64 `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The task name.
	//
	// example:
	//
	// Test task
	TaskName *string `json:"TaskName,omitempty" xml:"TaskName,omitempty"`
	// The task type. Valid values:
	//
	// - **1**: PREVIEW (preview)
	//
	// - **2**: FORECAST (forecast)
	//
	// - **3**: ROBOT (robot)
	//
	// example:
	//
	// 2
	TaskType *int32 `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s QueryOutboundTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryOutboundTaskRequest) GoString() string {
	return s.String()
}

func (s *QueryOutboundTaskRequest) GetAni() *string {
	return s.Ani
}

func (s *QueryOutboundTaskRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *QueryOutboundTaskRequest) GetDepartmentId() *string {
	return s.DepartmentId
}

func (s *QueryOutboundTaskRequest) GetEndDate() *string {
	return s.EndDate
}

func (s *QueryOutboundTaskRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *QueryOutboundTaskRequest) GetGroupName() *string {
	return s.GroupName
}

func (s *QueryOutboundTaskRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *QueryOutboundTaskRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryOutboundTaskRequest) GetSkillGroup() *int64 {
	return s.SkillGroup
}

func (s *QueryOutboundTaskRequest) GetStartDate() *string {
	return s.StartDate
}

func (s *QueryOutboundTaskRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *QueryOutboundTaskRequest) GetStatus() *string {
	return s.Status
}

func (s *QueryOutboundTaskRequest) GetTaskId() *int64 {
	return s.TaskId
}

func (s *QueryOutboundTaskRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *QueryOutboundTaskRequest) GetTaskType() *int32 {
	return s.TaskType
}

func (s *QueryOutboundTaskRequest) SetAni(v string) *QueryOutboundTaskRequest {
	s.Ani = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetCurrentPage(v int32) *QueryOutboundTaskRequest {
	s.CurrentPage = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetDepartmentId(v string) *QueryOutboundTaskRequest {
	s.DepartmentId = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetEndDate(v string) *QueryOutboundTaskRequest {
	s.EndDate = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetEndTime(v string) *QueryOutboundTaskRequest {
	s.EndTime = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetGroupName(v string) *QueryOutboundTaskRequest {
	s.GroupName = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetInstanceId(v string) *QueryOutboundTaskRequest {
	s.InstanceId = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetPageSize(v int32) *QueryOutboundTaskRequest {
	s.PageSize = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetSkillGroup(v int64) *QueryOutboundTaskRequest {
	s.SkillGroup = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetStartDate(v string) *QueryOutboundTaskRequest {
	s.StartDate = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetStartTime(v string) *QueryOutboundTaskRequest {
	s.StartTime = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetStatus(v string) *QueryOutboundTaskRequest {
	s.Status = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetTaskId(v int64) *QueryOutboundTaskRequest {
	s.TaskId = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetTaskName(v string) *QueryOutboundTaskRequest {
	s.TaskName = &v
	return s
}

func (s *QueryOutboundTaskRequest) SetTaskType(v int32) *QueryOutboundTaskRequest {
	s.TaskType = &v
	return s
}

func (s *QueryOutboundTaskRequest) Validate() error {
	return dara.Validate(s)
}

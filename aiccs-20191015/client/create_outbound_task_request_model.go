// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateOutboundTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAni(v string) *CreateOutboundTaskRequest
	GetAni() *string
	SetCallInfos(v string) *CreateOutboundTaskRequest
	GetCallInfos() *string
	SetDepartmentId(v int64) *CreateOutboundTaskRequest
	GetDepartmentId() *int64
	SetDescription(v string) *CreateOutboundTaskRequest
	GetDescription() *string
	SetEndDate(v string) *CreateOutboundTaskRequest
	GetEndDate() *string
	SetEndTime(v string) *CreateOutboundTaskRequest
	GetEndTime() *string
	SetExtAttrs(v string) *CreateOutboundTaskRequest
	GetExtAttrs() *string
	SetGroupName(v string) *CreateOutboundTaskRequest
	GetGroupName() *string
	SetInstanceId(v string) *CreateOutboundTaskRequest
	GetInstanceId() *string
	SetModel(v int32) *CreateOutboundTaskRequest
	GetModel() *int32
	SetRetryInterval(v int32) *CreateOutboundTaskRequest
	GetRetryInterval() *int32
	SetRetryTime(v int32) *CreateOutboundTaskRequest
	GetRetryTime() *int32
	SetSkillGroup(v int64) *CreateOutboundTaskRequest
	GetSkillGroup() *int64
	SetStartDate(v string) *CreateOutboundTaskRequest
	GetStartDate() *string
	SetStartTime(v string) *CreateOutboundTaskRequest
	GetStartTime() *string
	SetTaskName(v string) *CreateOutboundTaskRequest
	GetTaskName() *string
	SetTaskType(v int32) *CreateOutboundTaskRequest
	GetTaskType() *int32
}

type CreateOutboundTaskRequest struct {
	// The calling number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 130****1111
	Ani *string `json:"Ani,omitempty" xml:"Ani,omitempty"`
	// The call information.
	//
	// example:
	//
	// [{"dnis":"1","memberId":1133,"memberName":"Test member","priority":10}]
	CallInfos *string `json:"CallInfos,omitempty" xml:"CallInfos,omitempty"`
	// The department ID.
	//
	// example:
	//
	// 123456
	DepartmentId *int64 `json:"DepartmentId,omitempty" xml:"DepartmentId,omitempty"`
	// The task description.
	//
	// example:
	//
	// Test task description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The end date of the task execution. The maximum time span between the start time and the end time is 7 days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2020-08-09
	EndDate *string `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
	// The end time of the task execution.
	//
	// This parameter is required.
	//
	// example:
	//
	// 23:00:00
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The extended attributes.
	//
	// example:
	//
	// {"remark":"Outbound call test"}
	ExtAttrs *string `json:"ExtAttrs,omitempty" xml:"ExtAttrs,omitempty"`
	// The name of the skill group.
	//
	// example:
	//
	// Test skill group
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
	// Instance ID of the AICCS instance. You can obtain instance ID from the Artificial Intelligence Cloud Call Service console.
	//
	// This parameter is required.
	//
	// example:
	//
	// ccc_xp_pre***
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The model.
	//
	// example:
	//
	// 1
	Model *int32 `json:"Model,omitempty" xml:"Model,omitempty"`
	// The retry interval for unanswered calls. Unit: minutes.
	//
	// > The default value is empty. If the number of retries is greater than 0, this parameter is required. The minimum time granularity is minutes, and the maximum value can be set to 48 hours.
	//
	// example:
	//
	// 10
	RetryInterval *int32 `json:"RetryInterval,omitempty" xml:"RetryInterval,omitempty"`
	// The number of retries for unanswered calls. Default value: **0**. Maximum value: **3**.
	//
	// example:
	//
	// 1
	RetryTime *int32 `json:"RetryTime,omitempty" xml:"RetryTime,omitempty"`
	// The ID of the skill group.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	SkillGroup *int64 `json:"SkillGroup,omitempty" xml:"SkillGroup,omitempty"`
	// The start date of the task execution. The maximum time span between the start time and the end time is 7 days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2020-08-08
	StartDate *string `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
	// The start time of the task execution.
	//
	// This parameter is required.
	//
	// example:
	//
	// 09:09:09
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The task name.
	//
	// This parameter is required.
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
	// This parameter is required.
	//
	// example:
	//
	// 1
	TaskType *int32 `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s CreateOutboundTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateOutboundTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateOutboundTaskRequest) GetAni() *string {
	return s.Ani
}

func (s *CreateOutboundTaskRequest) GetCallInfos() *string {
	return s.CallInfos
}

func (s *CreateOutboundTaskRequest) GetDepartmentId() *int64 {
	return s.DepartmentId
}

func (s *CreateOutboundTaskRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateOutboundTaskRequest) GetEndDate() *string {
	return s.EndDate
}

func (s *CreateOutboundTaskRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *CreateOutboundTaskRequest) GetExtAttrs() *string {
	return s.ExtAttrs
}

func (s *CreateOutboundTaskRequest) GetGroupName() *string {
	return s.GroupName
}

func (s *CreateOutboundTaskRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateOutboundTaskRequest) GetModel() *int32 {
	return s.Model
}

func (s *CreateOutboundTaskRequest) GetRetryInterval() *int32 {
	return s.RetryInterval
}

func (s *CreateOutboundTaskRequest) GetRetryTime() *int32 {
	return s.RetryTime
}

func (s *CreateOutboundTaskRequest) GetSkillGroup() *int64 {
	return s.SkillGroup
}

func (s *CreateOutboundTaskRequest) GetStartDate() *string {
	return s.StartDate
}

func (s *CreateOutboundTaskRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *CreateOutboundTaskRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *CreateOutboundTaskRequest) GetTaskType() *int32 {
	return s.TaskType
}

func (s *CreateOutboundTaskRequest) SetAni(v string) *CreateOutboundTaskRequest {
	s.Ani = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetCallInfos(v string) *CreateOutboundTaskRequest {
	s.CallInfos = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetDepartmentId(v int64) *CreateOutboundTaskRequest {
	s.DepartmentId = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetDescription(v string) *CreateOutboundTaskRequest {
	s.Description = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetEndDate(v string) *CreateOutboundTaskRequest {
	s.EndDate = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetEndTime(v string) *CreateOutboundTaskRequest {
	s.EndTime = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetExtAttrs(v string) *CreateOutboundTaskRequest {
	s.ExtAttrs = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetGroupName(v string) *CreateOutboundTaskRequest {
	s.GroupName = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetInstanceId(v string) *CreateOutboundTaskRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetModel(v int32) *CreateOutboundTaskRequest {
	s.Model = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetRetryInterval(v int32) *CreateOutboundTaskRequest {
	s.RetryInterval = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetRetryTime(v int32) *CreateOutboundTaskRequest {
	s.RetryTime = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetSkillGroup(v int64) *CreateOutboundTaskRequest {
	s.SkillGroup = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetStartDate(v string) *CreateOutboundTaskRequest {
	s.StartDate = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetStartTime(v string) *CreateOutboundTaskRequest {
	s.StartTime = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetTaskName(v string) *CreateOutboundTaskRequest {
	s.TaskName = &v
	return s
}

func (s *CreateOutboundTaskRequest) SetTaskType(v int32) *CreateOutboundTaskRequest {
	s.TaskType = &v
	return s
}

func (s *CreateOutboundTaskRequest) Validate() error {
	return dara.Validate(s)
}

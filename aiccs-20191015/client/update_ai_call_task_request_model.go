// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAiCallTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCallDay(v []*string) *UpdateAiCallTaskRequest
	GetCallDay() []*string
	SetCallExpireDate(v string) *UpdateAiCallTaskRequest
	GetCallExpireDate() *string
	SetCallExpireMinutes(v int64) *UpdateAiCallTaskRequest
	GetCallExpireMinutes() *int64
	SetCallExpireType(v int64) *UpdateAiCallTaskRequest
	GetCallExpireType() *int64
	SetCallRetryInterval(v int64) *UpdateAiCallTaskRequest
	GetCallRetryInterval() *int64
	SetCallRetryReason(v []*string) *UpdateAiCallTaskRequest
	GetCallRetryReason() []*string
	SetCallRetryTimes(v int64) *UpdateAiCallTaskRequest
	GetCallRetryTimes() *int64
	SetCallTime(v []*string) *UpdateAiCallTaskRequest
	GetCallTime() []*string
	SetCallableTime(v []*string) *UpdateAiCallTaskRequest
	GetCallableTime() []*string
	SetLineEncoding(v string) *UpdateAiCallTaskRequest
	GetLineEncoding() *string
	SetLinePhoneNum(v string) *UpdateAiCallTaskRequest
	GetLinePhoneNum() *string
	SetMissCallRetry(v bool) *UpdateAiCallTaskRequest
	GetMissCallRetry() *bool
	SetOwnerId(v int64) *UpdateAiCallTaskRequest
	GetOwnerId() *int64
	SetPhoneType(v int64) *UpdateAiCallTaskRequest
	GetPhoneType() *int64
	SetResourceOwnerAccount(v string) *UpdateAiCallTaskRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *UpdateAiCallTaskRequest
	GetResourceOwnerId() *int64
	SetSource(v int64) *UpdateAiCallTaskRequest
	GetSource() *int64
	SetStartType(v string) *UpdateAiCallTaskRequest
	GetStartType() *string
	SetTaskCps(v int64) *UpdateAiCallTaskRequest
	GetTaskCps() *int64
	SetTaskId(v string) *UpdateAiCallTaskRequest
	GetTaskId() *string
	SetTaskName(v string) *UpdateAiCallTaskRequest
	GetTaskName() *string
	SetTaskStartTime(v int64) *UpdateAiCallTaskRequest
	GetTaskStartTime() *int64
	SetVirtualNumber(v string) *UpdateAiCallTaskRequest
	GetVirtualNumber() *string
}

type UpdateAiCallTaskRequest struct {
	// The allowed calling days.
	//
	// This parameter is required.
	CallDay []*string `json:"CallDay,omitempty" xml:"CallDay,omitempty" type:"Repeated"`
	// The expiration date for outbound call details, which specifies the exact end time. Format: YYYY-MM-DD HH:mm:ss.
	//
	// example:
	//
	// 2026-07-30 20:00:20
	CallExpireDate *string `json:"CallExpireDate,omitempty" xml:"CallExpireDate,omitempty"`
	// The expiration duration for outbound call details. Unit: minutes.
	//
	// example:
	//
	// 10
	CallExpireMinutes *int64 `json:"CallExpireMinutes,omitempty" xml:"CallExpireMinutes,omitempty"`
	// The validity period type for outbound calls. Valid values:
	//
	// 0: Long-term validity.
	//
	// 1: Valid for a specified period after import.
	//
	// 2: Valid until a specified time.
	//
	// example:
	//
	// 0
	CallExpireType *int64 `json:"CallExpireType,omitempty" xml:"CallExpireType,omitempty"`
	// The retry interval. Unit: minutes. The value cannot exceed 120.
	//
	// example:
	//
	// 25
	CallRetryInterval *int64 `json:"CallRetryInterval,omitempty" xml:"CallRetryInterval,omitempty"`
	// The reasons for retrying failed calls.
	CallRetryReason []*string `json:"CallRetryReason,omitempty" xml:"CallRetryReason,omitempty" type:"Repeated"`
	// The maximum number of retries. The value cannot exceed 3.
	//
	// example:
	//
	// 2
	CallRetryTimes *int64 `json:"CallRetryTimes,omitempty" xml:"CallRetryTimes,omitempty"`
	// The allowed calling periods.
	//
	// This parameter is required.
	CallTime []*string `json:"CallTime,omitempty" xml:"CallTime,omitempty" type:"Repeated"`
	// The list of allowed calling time periods. Each element is represented as a JSON string that contains startTime and endTime.
	CallableTime []*string `json:"CallableTime,omitempty" xml:"CallableTime,omitempty" type:"Repeated"`
	// The line encoding.
	//
	// example:
	//
	// JILIANG_***_***_NET
	LineEncoding *string `json:"LineEncoding,omitempty" xml:"LineEncoding,omitempty"`
	// The phone number of the customer-provided line.
	//
	// example:
	//
	// 152****3120
	LinePhoneNum *string `json:"LinePhoneNum,omitempty" xml:"LinePhoneNum,omitempty"`
	// Specifies whether to enable retries. Valid values:
	//
	// - true: Enables retries.
	//
	// - false: Disables retries. This is the default value.
	//
	// example:
	//
	// true
	MissCallRetry *bool  `json:"MissCallRetry,omitempty" xml:"MissCallRetry,omitempty"`
	OwnerId       *int64 `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The number type. This parameter is used when the creation source is engine creation. Valid values:
	//
	// 0: Alibaba Cloud number.
	//
	// 1: Customer-provided line.
	//
	// example:
	//
	// 0
	PhoneType            *int64  `json:"PhoneType,omitempty" xml:"PhoneType,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The creation source. Valid values:
	//
	// 0: Created by an agent.
	//
	// 1: Created by an engine.
	//
	// This parameter cannot be modified and does not need to be specified.
	//
	// example:
	//
	// 0
	Source *int64 `json:"Source,omitempty" xml:"Source,omitempty"`
	// The start mode. Valid values:
	//
	// - IMMEDIATE: Starts the task immediately.
	//
	// - SCHEDULE: Starts the task at a scheduled time.
	//
	// This parameter is required.
	//
	// example:
	//
	// IMMEDIATE
	StartType *string `json:"StartType,omitempty" xml:"StartType,omitempty"`
	// The task concurrency. The value cannot exceed 500.
	//
	// This parameter is required.
	//
	// example:
	//
	// 57
	TaskCps *int64 `json:"TaskCps,omitempty" xml:"TaskCps,omitempty"`
	// The ID of the task to be updated.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1187**************
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The name of the task. The name must be unique within the same account.
	//
	// This parameter is required.
	//
	// example:
	//
	// Test task
	TaskName *string `json:"TaskName,omitempty" xml:"TaskName,omitempty"`
	// The preset start time of the task. The value is a timestamp in milliseconds. This parameter is valid and required only when the StartType parameter is set to SCHEDULE. The task automatically starts at the specified time.
	//
	// example:
	//
	// 1748923429000
	TaskStartTime *int64 `json:"TaskStartTime,omitempty" xml:"TaskStartTime,omitempty"`
	// The service instance used for outbound calls.
	//
	// example:
	//
	// 0537022*****
	VirtualNumber *string `json:"VirtualNumber,omitempty" xml:"VirtualNumber,omitempty"`
}

func (s UpdateAiCallTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAiCallTaskRequest) GoString() string {
	return s.String()
}

func (s *UpdateAiCallTaskRequest) GetCallDay() []*string {
	return s.CallDay
}

func (s *UpdateAiCallTaskRequest) GetCallExpireDate() *string {
	return s.CallExpireDate
}

func (s *UpdateAiCallTaskRequest) GetCallExpireMinutes() *int64 {
	return s.CallExpireMinutes
}

func (s *UpdateAiCallTaskRequest) GetCallExpireType() *int64 {
	return s.CallExpireType
}

func (s *UpdateAiCallTaskRequest) GetCallRetryInterval() *int64 {
	return s.CallRetryInterval
}

func (s *UpdateAiCallTaskRequest) GetCallRetryReason() []*string {
	return s.CallRetryReason
}

func (s *UpdateAiCallTaskRequest) GetCallRetryTimes() *int64 {
	return s.CallRetryTimes
}

func (s *UpdateAiCallTaskRequest) GetCallTime() []*string {
	return s.CallTime
}

func (s *UpdateAiCallTaskRequest) GetCallableTime() []*string {
	return s.CallableTime
}

func (s *UpdateAiCallTaskRequest) GetLineEncoding() *string {
	return s.LineEncoding
}

func (s *UpdateAiCallTaskRequest) GetLinePhoneNum() *string {
	return s.LinePhoneNum
}

func (s *UpdateAiCallTaskRequest) GetMissCallRetry() *bool {
	return s.MissCallRetry
}

func (s *UpdateAiCallTaskRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *UpdateAiCallTaskRequest) GetPhoneType() *int64 {
	return s.PhoneType
}

func (s *UpdateAiCallTaskRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *UpdateAiCallTaskRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *UpdateAiCallTaskRequest) GetSource() *int64 {
	return s.Source
}

func (s *UpdateAiCallTaskRequest) GetStartType() *string {
	return s.StartType
}

func (s *UpdateAiCallTaskRequest) GetTaskCps() *int64 {
	return s.TaskCps
}

func (s *UpdateAiCallTaskRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *UpdateAiCallTaskRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *UpdateAiCallTaskRequest) GetTaskStartTime() *int64 {
	return s.TaskStartTime
}

func (s *UpdateAiCallTaskRequest) GetVirtualNumber() *string {
	return s.VirtualNumber
}

func (s *UpdateAiCallTaskRequest) SetCallDay(v []*string) *UpdateAiCallTaskRequest {
	s.CallDay = v
	return s
}

func (s *UpdateAiCallTaskRequest) SetCallExpireDate(v string) *UpdateAiCallTaskRequest {
	s.CallExpireDate = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetCallExpireMinutes(v int64) *UpdateAiCallTaskRequest {
	s.CallExpireMinutes = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetCallExpireType(v int64) *UpdateAiCallTaskRequest {
	s.CallExpireType = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetCallRetryInterval(v int64) *UpdateAiCallTaskRequest {
	s.CallRetryInterval = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetCallRetryReason(v []*string) *UpdateAiCallTaskRequest {
	s.CallRetryReason = v
	return s
}

func (s *UpdateAiCallTaskRequest) SetCallRetryTimes(v int64) *UpdateAiCallTaskRequest {
	s.CallRetryTimes = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetCallTime(v []*string) *UpdateAiCallTaskRequest {
	s.CallTime = v
	return s
}

func (s *UpdateAiCallTaskRequest) SetCallableTime(v []*string) *UpdateAiCallTaskRequest {
	s.CallableTime = v
	return s
}

func (s *UpdateAiCallTaskRequest) SetLineEncoding(v string) *UpdateAiCallTaskRequest {
	s.LineEncoding = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetLinePhoneNum(v string) *UpdateAiCallTaskRequest {
	s.LinePhoneNum = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetMissCallRetry(v bool) *UpdateAiCallTaskRequest {
	s.MissCallRetry = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetOwnerId(v int64) *UpdateAiCallTaskRequest {
	s.OwnerId = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetPhoneType(v int64) *UpdateAiCallTaskRequest {
	s.PhoneType = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetResourceOwnerAccount(v string) *UpdateAiCallTaskRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetResourceOwnerId(v int64) *UpdateAiCallTaskRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetSource(v int64) *UpdateAiCallTaskRequest {
	s.Source = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetStartType(v string) *UpdateAiCallTaskRequest {
	s.StartType = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetTaskCps(v int64) *UpdateAiCallTaskRequest {
	s.TaskCps = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetTaskId(v string) *UpdateAiCallTaskRequest {
	s.TaskId = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetTaskName(v string) *UpdateAiCallTaskRequest {
	s.TaskName = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetTaskStartTime(v int64) *UpdateAiCallTaskRequest {
	s.TaskStartTime = &v
	return s
}

func (s *UpdateAiCallTaskRequest) SetVirtualNumber(v string) *UpdateAiCallTaskRequest {
	s.VirtualNumber = &v
	return s
}

func (s *UpdateAiCallTaskRequest) Validate() error {
	return dara.Validate(s)
}

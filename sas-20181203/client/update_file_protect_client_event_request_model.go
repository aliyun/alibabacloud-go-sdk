// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFileProtectClientEventRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertLevels(v []*int32) *UpdateFileProtectClientEventRequest
	GetAlertLevels() []*int32
	SetEndTime(v int64) *UpdateFileProtectClientEventRequest
	GetEndTime() *int64
	SetExcludeIdList(v []*int64) *UpdateFileProtectClientEventRequest
	GetExcludeIdList() []*int64
	SetFilePath(v string) *UpdateFileProtectClientEventRequest
	GetFilePath() *string
	SetIdList(v []*int64) *UpdateFileProtectClientEventRequest
	GetIdList() []*int64
	SetInstanceId(v string) *UpdateFileProtectClientEventRequest
	GetInstanceId() *string
	SetInstanceName(v string) *UpdateFileProtectClientEventRequest
	GetInstanceName() *string
	SetInternetIp(v string) *UpdateFileProtectClientEventRequest
	GetInternetIp() *string
	SetIntranetIp(v string) *UpdateFileProtectClientEventRequest
	GetIntranetIp() *string
	SetNewStatus(v int32) *UpdateFileProtectClientEventRequest
	GetNewStatus() *int32
	SetOperation(v string) *UpdateFileProtectClientEventRequest
	GetOperation() *string
	SetProcPath(v string) *UpdateFileProtectClientEventRequest
	GetProcPath() *string
	SetRemark(v []*string) *UpdateFileProtectClientEventRequest
	GetRemark() []*string
	SetResourceDirectoryAccountId(v int64) *UpdateFileProtectClientEventRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleName(v string) *UpdateFileProtectClientEventRequest
	GetRuleName() *string
	SetSelectAll(v bool) *UpdateFileProtectClientEventRequest
	GetSelectAll() *bool
	SetStartTime(v int64) *UpdateFileProtectClientEventRequest
	GetStartTime() *int64
	SetStatus(v string) *UpdateFileProtectClientEventRequest
	GetStatus() *string
	SetUuid(v string) *UpdateFileProtectClientEventRequest
	GetUuid() *string
}

type UpdateFileProtectClientEventRequest struct {
	// The list of alert notification levels.
	AlertLevels []*int32 `json:"AlertLevels,omitempty" xml:"AlertLevels,omitempty" type:"Repeated"`
	// The end time.
	//
	// example:
	//
	// 1650470399999
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The list of excluded event IDs.
	ExcludeIdList []*int64 `json:"ExcludeIdList,omitempty" xml:"ExcludeIdList,omitempty" type:"Repeated"`
	// The path of the file.
	//
	// example:
	//
	// /etc/pam****
	FilePath *string `json:"FilePath,omitempty" xml:"FilePath,omitempty"`
	// The list of event IDs.
	IdList []*int64 `json:"IdList,omitempty" xml:"IdList,omitempty" type:"Repeated"`
	// The ID of the asset instance.
	//
	// example:
	//
	// i-bp1fu4aqltf1huhc****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the asset instance.
	//
	// example:
	//
	// test
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The public IP address.
	//
	// example:
	//
	// 120.27.XX.XX
	InternetIp *string `json:"InternetIp,omitempty" xml:"InternetIp,omitempty"`
	// The internal IP address.
	//
	// example:
	//
	// 172.26.XX.XX
	IntranetIp *string `json:"IntranetIp,omitempty" xml:"IntranetIp,omitempty"`
	// The new status. Valid values:
	//
	// - **0**: Unhandled.
	//
	// - **1**: Handled.
	//
	// - **2**: Whitelisted.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	NewStatus *int32 `json:"NewStatus,omitempty" xml:"NewStatus,omitempty"`
	// The type of the current operation.
	//
	// example:
	//
	// READ
	Operation *string `json:"Operation,omitempty" xml:"Operation,omitempty"`
	// The path of the process.
	//
	// example:
	//
	// /root/1111/****
	ProcPath *string `json:"ProcPath,omitempty" xml:"ProcPath,omitempty"`
	// The remark.
	//
	// This parameter is required when SelectAll is set to true. If this parameter is not provided, the service returns an HTTP 500 error with the error code -100.
	Remark []*string `json:"Remark,omitempty" xml:"Remark,omitempty" type:"Repeated"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The name of the rule.
	//
	// example:
	//
	// tetsRule
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// Specifies whether to select all events.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	SelectAll *bool `json:"SelectAll,omitempty" xml:"SelectAll,omitempty"`
	// The start time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1649260800000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The status of the event. Valid values:
	//
	// - **0**: Unhandled.
	//
	// - **1**: Handled.
	//
	// - **2**: Whitelisted.
	//
	// example:
	//
	// 1
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The UUID of the protected server.
	//
	// example:
	//
	// ae1527a9-2308-46ab-b10a-48ae7ff7****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s UpdateFileProtectClientEventRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateFileProtectClientEventRequest) GoString() string {
	return s.String()
}

func (s *UpdateFileProtectClientEventRequest) GetAlertLevels() []*int32 {
	return s.AlertLevels
}

func (s *UpdateFileProtectClientEventRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *UpdateFileProtectClientEventRequest) GetExcludeIdList() []*int64 {
	return s.ExcludeIdList
}

func (s *UpdateFileProtectClientEventRequest) GetFilePath() *string {
	return s.FilePath
}

func (s *UpdateFileProtectClientEventRequest) GetIdList() []*int64 {
	return s.IdList
}

func (s *UpdateFileProtectClientEventRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpdateFileProtectClientEventRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *UpdateFileProtectClientEventRequest) GetInternetIp() *string {
	return s.InternetIp
}

func (s *UpdateFileProtectClientEventRequest) GetIntranetIp() *string {
	return s.IntranetIp
}

func (s *UpdateFileProtectClientEventRequest) GetNewStatus() *int32 {
	return s.NewStatus
}

func (s *UpdateFileProtectClientEventRequest) GetOperation() *string {
	return s.Operation
}

func (s *UpdateFileProtectClientEventRequest) GetProcPath() *string {
	return s.ProcPath
}

func (s *UpdateFileProtectClientEventRequest) GetRemark() []*string {
	return s.Remark
}

func (s *UpdateFileProtectClientEventRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateFileProtectClientEventRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *UpdateFileProtectClientEventRequest) GetSelectAll() *bool {
	return s.SelectAll
}

func (s *UpdateFileProtectClientEventRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *UpdateFileProtectClientEventRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdateFileProtectClientEventRequest) GetUuid() *string {
	return s.Uuid
}

func (s *UpdateFileProtectClientEventRequest) SetAlertLevels(v []*int32) *UpdateFileProtectClientEventRequest {
	s.AlertLevels = v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetEndTime(v int64) *UpdateFileProtectClientEventRequest {
	s.EndTime = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetExcludeIdList(v []*int64) *UpdateFileProtectClientEventRequest {
	s.ExcludeIdList = v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetFilePath(v string) *UpdateFileProtectClientEventRequest {
	s.FilePath = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetIdList(v []*int64) *UpdateFileProtectClientEventRequest {
	s.IdList = v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetInstanceId(v string) *UpdateFileProtectClientEventRequest {
	s.InstanceId = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetInstanceName(v string) *UpdateFileProtectClientEventRequest {
	s.InstanceName = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetInternetIp(v string) *UpdateFileProtectClientEventRequest {
	s.InternetIp = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetIntranetIp(v string) *UpdateFileProtectClientEventRequest {
	s.IntranetIp = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetNewStatus(v int32) *UpdateFileProtectClientEventRequest {
	s.NewStatus = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetOperation(v string) *UpdateFileProtectClientEventRequest {
	s.Operation = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetProcPath(v string) *UpdateFileProtectClientEventRequest {
	s.ProcPath = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetRemark(v []*string) *UpdateFileProtectClientEventRequest {
	s.Remark = v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetResourceDirectoryAccountId(v int64) *UpdateFileProtectClientEventRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetRuleName(v string) *UpdateFileProtectClientEventRequest {
	s.RuleName = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetSelectAll(v bool) *UpdateFileProtectClientEventRequest {
	s.SelectAll = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetStartTime(v int64) *UpdateFileProtectClientEventRequest {
	s.StartTime = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetStatus(v string) *UpdateFileProtectClientEventRequest {
	s.Status = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) SetUuid(v string) *UpdateFileProtectClientEventRequest {
	s.Uuid = &v
	return s
}

func (s *UpdateFileProtectClientEventRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFileProtectClientEventRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertLevels(v []*int32) *ListFileProtectClientEventRequest
	GetAlertLevels() []*int32
	SetCurrentPage(v int32) *ListFileProtectClientEventRequest
	GetCurrentPage() *int32
	SetEndTime(v int64) *ListFileProtectClientEventRequest
	GetEndTime() *int64
	SetFilePath(v string) *ListFileProtectClientEventRequest
	GetFilePath() *string
	SetInstanceId(v string) *ListFileProtectClientEventRequest
	GetInstanceId() *string
	SetInstanceName(v string) *ListFileProtectClientEventRequest
	GetInstanceName() *string
	SetInternetIp(v string) *ListFileProtectClientEventRequest
	GetInternetIp() *string
	SetIntranetIp(v string) *ListFileProtectClientEventRequest
	GetIntranetIp() *string
	SetOperation(v string) *ListFileProtectClientEventRequest
	GetOperation() *string
	SetPageSize(v int32) *ListFileProtectClientEventRequest
	GetPageSize() *int32
	SetProcPath(v string) *ListFileProtectClientEventRequest
	GetProcPath() *string
	SetResourceDirectoryAccountId(v int64) *ListFileProtectClientEventRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleName(v string) *ListFileProtectClientEventRequest
	GetRuleName() *string
	SetStartTime(v int64) *ListFileProtectClientEventRequest
	GetStartTime() *int64
	SetStatus(v string) *ListFileProtectClientEventRequest
	GetStatus() *string
	SetUuid(v string) *ListFileProtectClientEventRequest
	GetUuid() *string
}

type ListFileProtectClientEventRequest struct {
	// The list of alert notification levels.
	AlertLevels []*int32 `json:"AlertLevels,omitempty" xml:"AlertLevels,omitempty" type:"Repeated"`
	// The page number of the current page in a paging query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The end time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1650470399999
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The path of the file.
	//
	// example:
	//
	// /etc/pam****
	FilePath *string `json:"FilePath,omitempty" xml:"FilePath,omitempty"`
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
	// ca_cpm_****
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The public IP address.
	//
	// example:
	//
	// 120.27.XX.XX
	InternetIp *string `json:"InternetIp,omitempty" xml:"InternetIp,omitempty"`
	// The private IP address.
	//
	// example:
	//
	// 172.26.XX.XX
	IntranetIp *string `json:"IntranetIp,omitempty" xml:"IntranetIp,omitempty"`
	// The type of operation performed on the file. Valid values:
	//
	// - **DELETE**: File deletion.
	//
	// - **WRITE**: File write.
	//
	// - **READ**: File read.
	//
	// - **RENAME**: File rename.
	//
	// - **CHOWN**: File owner and group change.
	//
	// example:
	//
	// READ
	Operation *string `json:"Operation,omitempty" xml:"Operation,omitempty"`
	// The maximum number of entries to return per page in a paging query.
	//
	// example:
	//
	// 100
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The path of the process.
	//
	// example:
	//
	// c:/windows/system32/i****
	ProcPath *string `json:"ProcPath,omitempty" xml:"ProcPath,omitempty"`
	// The ID of the member account in the resource folder (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The name of the rule.
	//
	// example:
	//
	// text-001
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The start time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1650470399999
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The event status. Valid values:
	//
	// - **0**: Unhandled.
	//
	// - **1**: Handled.
	//
	// - **2**: Whitelisted.
	//
	// example:
	//
	// 0
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The UUID of the server to query.
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain this parameter.
	//
	// example:
	//
	// 4fe8e1cd-3c37-4851-b9de-124da32c****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s ListFileProtectClientEventRequest) String() string {
	return dara.Prettify(s)
}

func (s ListFileProtectClientEventRequest) GoString() string {
	return s.String()
}

func (s *ListFileProtectClientEventRequest) GetAlertLevels() []*int32 {
	return s.AlertLevels
}

func (s *ListFileProtectClientEventRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListFileProtectClientEventRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListFileProtectClientEventRequest) GetFilePath() *string {
	return s.FilePath
}

func (s *ListFileProtectClientEventRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListFileProtectClientEventRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ListFileProtectClientEventRequest) GetInternetIp() *string {
	return s.InternetIp
}

func (s *ListFileProtectClientEventRequest) GetIntranetIp() *string {
	return s.IntranetIp
}

func (s *ListFileProtectClientEventRequest) GetOperation() *string {
	return s.Operation
}

func (s *ListFileProtectClientEventRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListFileProtectClientEventRequest) GetProcPath() *string {
	return s.ProcPath
}

func (s *ListFileProtectClientEventRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListFileProtectClientEventRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *ListFileProtectClientEventRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListFileProtectClientEventRequest) GetStatus() *string {
	return s.Status
}

func (s *ListFileProtectClientEventRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ListFileProtectClientEventRequest) SetAlertLevels(v []*int32) *ListFileProtectClientEventRequest {
	s.AlertLevels = v
	return s
}

func (s *ListFileProtectClientEventRequest) SetCurrentPage(v int32) *ListFileProtectClientEventRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetEndTime(v int64) *ListFileProtectClientEventRequest {
	s.EndTime = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetFilePath(v string) *ListFileProtectClientEventRequest {
	s.FilePath = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetInstanceId(v string) *ListFileProtectClientEventRequest {
	s.InstanceId = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetInstanceName(v string) *ListFileProtectClientEventRequest {
	s.InstanceName = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetInternetIp(v string) *ListFileProtectClientEventRequest {
	s.InternetIp = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetIntranetIp(v string) *ListFileProtectClientEventRequest {
	s.IntranetIp = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetOperation(v string) *ListFileProtectClientEventRequest {
	s.Operation = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetPageSize(v int32) *ListFileProtectClientEventRequest {
	s.PageSize = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetProcPath(v string) *ListFileProtectClientEventRequest {
	s.ProcPath = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetResourceDirectoryAccountId(v int64) *ListFileProtectClientEventRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetRuleName(v string) *ListFileProtectClientEventRequest {
	s.RuleName = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetStartTime(v int64) *ListFileProtectClientEventRequest {
	s.StartTime = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetStatus(v string) *ListFileProtectClientEventRequest {
	s.Status = &v
	return s
}

func (s *ListFileProtectClientEventRequest) SetUuid(v string) *ListFileProtectClientEventRequest {
	s.Uuid = &v
	return s
}

func (s *ListFileProtectClientEventRequest) Validate() error {
	return dara.Validate(s)
}

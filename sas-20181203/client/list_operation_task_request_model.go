// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOperationTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckId(v int64) *ListOperationTaskRequest
	GetCheckId() *int64
	SetCurrentPage(v int32) *ListOperationTaskRequest
	GetCurrentPage() *int32
	SetLang(v string) *ListOperationTaskRequest
	GetLang() *string
	SetOperationTaskInstances(v []*ListOperationTaskRequestOperationTaskInstances) *ListOperationTaskRequest
	GetOperationTaskInstances() []*ListOperationTaskRequestOperationTaskInstances
	SetPageSize(v int32) *ListOperationTaskRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListOperationTaskRequest
	GetResourceDirectoryAccountId() *int64
	SetStatuses(v []*string) *ListOperationTaskRequest
	GetStatuses() []*string
	SetTaskId(v string) *ListOperationTaskRequest
	GetTaskId() *string
	SetType(v string) *ListOperationTaskRequest
	GetType() *string
}

type ListOperationTaskRequest struct {
	// The ID of the check item.
	//
	// > You can call the [ListCheckResult](~~ListCheckResult~~) operation to obtain the check item ID.
	//
	// example:
	//
	// 76
	CheckId *int64 `json:"CheckId,omitempty" xml:"CheckId,omitempty"`
	// The page number of the current page returned in a paging query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The instance information of the operation task to query.
	OperationTaskInstances []*ListOperationTaskRequestOperationTaskInstances `json:"OperationTaskInstances,omitempty" xml:"OperationTaskInstances,omitempty" type:"Repeated"`
	// The maximum number of entries to return on each page in a paging query.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of task statuses. Separate multiple statuses with commas (,). Valid values:
	//
	// - **INIT**: initialized
	//
	// - **FAIL**: failed
	//
	// - **THROTTLING**: throttled
	//
	// - **IN_BACKUP**: backing up
	//
	// - **BACKED_UP**: backed up
	//
	// - **BACKUP_FAIL**: backup failed
	//
	// - **REPAIRING**: repairing
	//
	// - **REPAIR_SUCCESS**: repair succeeded
	//
	// - **REPAIR_FAIL**: repair failed
	//
	// - **REPAIR_SUCCESS_VERIFYING**: verifying repair success
	//
	// - **REPAIR_SUCCESS_UNVERIFIED**: repair success verification failed
	//
	// - **REPAIR_SUCCESS_VERIFIED**: repair success verified
	//
	// - **REPAIR_RE_EXECUTE**: re-executing repair
	//
	// - **ROLL_BACKING**: rolling back
	//
	// - **ROLL_BACKED**: rolled back
	//
	// - **ROLL_BACK_FAIL**: rollback failed
	//
	// - **ROLL_BACK_INIT**: rollback initiated
	//
	// - **ROLL_BACK_VERIFYING**: verifying rollback success
	//
	// - **ROLL_BACK_UNVERIFIED**: rollback success verification failed
	//
	// - **ROLL_BACK_VERIFIED**: rollback success verified
	Statuses []*string `json:"Statuses,omitempty" xml:"Statuses,omitempty" type:"Repeated"`
	// The ID of the task to query.
	//
	// example:
	//
	// d7b2acf8d362742123e4a84e1bf8****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The type of the operation task to query. Valid values:
	//
	// - REPAIR: repair
	//
	// - ROLLBACK: rollback
	//
	// example:
	//
	// REPAIR
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListOperationTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s ListOperationTaskRequest) GoString() string {
	return s.String()
}

func (s *ListOperationTaskRequest) GetCheckId() *int64 {
	return s.CheckId
}

func (s *ListOperationTaskRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListOperationTaskRequest) GetLang() *string {
	return s.Lang
}

func (s *ListOperationTaskRequest) GetOperationTaskInstances() []*ListOperationTaskRequestOperationTaskInstances {
	return s.OperationTaskInstances
}

func (s *ListOperationTaskRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListOperationTaskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListOperationTaskRequest) GetStatuses() []*string {
	return s.Statuses
}

func (s *ListOperationTaskRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *ListOperationTaskRequest) GetType() *string {
	return s.Type
}

func (s *ListOperationTaskRequest) SetCheckId(v int64) *ListOperationTaskRequest {
	s.CheckId = &v
	return s
}

func (s *ListOperationTaskRequest) SetCurrentPage(v int32) *ListOperationTaskRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListOperationTaskRequest) SetLang(v string) *ListOperationTaskRequest {
	s.Lang = &v
	return s
}

func (s *ListOperationTaskRequest) SetOperationTaskInstances(v []*ListOperationTaskRequestOperationTaskInstances) *ListOperationTaskRequest {
	s.OperationTaskInstances = v
	return s
}

func (s *ListOperationTaskRequest) SetPageSize(v int32) *ListOperationTaskRequest {
	s.PageSize = &v
	return s
}

func (s *ListOperationTaskRequest) SetResourceDirectoryAccountId(v int64) *ListOperationTaskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListOperationTaskRequest) SetStatuses(v []*string) *ListOperationTaskRequest {
	s.Statuses = v
	return s
}

func (s *ListOperationTaskRequest) SetTaskId(v string) *ListOperationTaskRequest {
	s.TaskId = &v
	return s
}

func (s *ListOperationTaskRequest) SetType(v string) *ListOperationTaskRequest {
	s.Type = &v
	return s
}

func (s *ListOperationTaskRequest) Validate() error {
	if s.OperationTaskInstances != nil {
		for _, item := range s.OperationTaskInstances {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListOperationTaskRequestOperationTaskInstances struct {
	// The instance ID of the server.
	//
	// example:
	//
	// am-bp1vy2yaj1nvx****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region ID of the instance.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The cloud asset vendor.
	//
	// example:
	//
	// ALIYUN
	Vendor *string `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s ListOperationTaskRequestOperationTaskInstances) String() string {
	return dara.Prettify(s)
}

func (s ListOperationTaskRequestOperationTaskInstances) GoString() string {
	return s.String()
}

func (s *ListOperationTaskRequestOperationTaskInstances) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListOperationTaskRequestOperationTaskInstances) GetRegionId() *string {
	return s.RegionId
}

func (s *ListOperationTaskRequestOperationTaskInstances) GetVendor() *string {
	return s.Vendor
}

func (s *ListOperationTaskRequestOperationTaskInstances) SetInstanceId(v string) *ListOperationTaskRequestOperationTaskInstances {
	s.InstanceId = &v
	return s
}

func (s *ListOperationTaskRequestOperationTaskInstances) SetRegionId(v string) *ListOperationTaskRequestOperationTaskInstances {
	s.RegionId = &v
	return s
}

func (s *ListOperationTaskRequestOperationTaskInstances) SetVendor(v string) *ListOperationTaskRequestOperationTaskInstances {
	s.Vendor = &v
	return s
}

func (s *ListOperationTaskRequestOperationTaskInstances) Validate() error {
	return dara.Validate(s)
}

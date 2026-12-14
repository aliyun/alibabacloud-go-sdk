// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryTaskDetailHistoryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPageCursor(v *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) *QueryTaskDetailHistoryResponseBody
	GetCurrentPageCursor() *QueryTaskDetailHistoryResponseBodyCurrentPageCursor
	SetNextPageCursor(v *QueryTaskDetailHistoryResponseBodyNextPageCursor) *QueryTaskDetailHistoryResponseBody
	GetNextPageCursor() *QueryTaskDetailHistoryResponseBodyNextPageCursor
	SetObjects(v []*QueryTaskDetailHistoryResponseBodyObjects) *QueryTaskDetailHistoryResponseBody
	GetObjects() []*QueryTaskDetailHistoryResponseBodyObjects
	SetPageSize(v int32) *QueryTaskDetailHistoryResponseBody
	GetPageSize() *int32
	SetPrePageCursor(v *QueryTaskDetailHistoryResponseBodyPrePageCursor) *QueryTaskDetailHistoryResponseBody
	GetPrePageCursor() *QueryTaskDetailHistoryResponseBodyPrePageCursor
	SetRequestId(v string) *QueryTaskDetailHistoryResponseBody
	GetRequestId() *string
}

type QueryTaskDetailHistoryResponseBody struct {
	// The cursor of the current page.
	CurrentPageCursor *QueryTaskDetailHistoryResponseBodyCurrentPageCursor `json:"CurrentPageCursor,omitempty" xml:"CurrentPageCursor,omitempty" type:"Struct"`
	// The cursor of the next page.
	NextPageCursor *QueryTaskDetailHistoryResponseBodyNextPageCursor `json:"NextPageCursor,omitempty" xml:"NextPageCursor,omitempty" type:"Struct"`
	// The task detail information.
	Objects []*QueryTaskDetailHistoryResponseBodyObjects `json:"Objects,omitempty" xml:"Objects,omitempty" type:"Repeated"`
	// The page size.
	//
	// example:
	//
	// 2
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The cursor of the previous page.
	PrePageCursor *QueryTaskDetailHistoryResponseBodyPrePageCursor `json:"PrePageCursor,omitempty" xml:"PrePageCursor,omitempty" type:"Struct"`
	// The unique request ID.
	//
	// example:
	//
	// 548CAE74-88F8-402F-8C12-97E747389C51
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s QueryTaskDetailHistoryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryTaskDetailHistoryResponseBody) GoString() string {
	return s.String()
}

func (s *QueryTaskDetailHistoryResponseBody) GetCurrentPageCursor() *QueryTaskDetailHistoryResponseBodyCurrentPageCursor {
	return s.CurrentPageCursor
}

func (s *QueryTaskDetailHistoryResponseBody) GetNextPageCursor() *QueryTaskDetailHistoryResponseBodyNextPageCursor {
	return s.NextPageCursor
}

func (s *QueryTaskDetailHistoryResponseBody) GetObjects() []*QueryTaskDetailHistoryResponseBodyObjects {
	return s.Objects
}

func (s *QueryTaskDetailHistoryResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryTaskDetailHistoryResponseBody) GetPrePageCursor() *QueryTaskDetailHistoryResponseBodyPrePageCursor {
	return s.PrePageCursor
}

func (s *QueryTaskDetailHistoryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryTaskDetailHistoryResponseBody) SetCurrentPageCursor(v *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) *QueryTaskDetailHistoryResponseBody {
	s.CurrentPageCursor = v
	return s
}

func (s *QueryTaskDetailHistoryResponseBody) SetNextPageCursor(v *QueryTaskDetailHistoryResponseBodyNextPageCursor) *QueryTaskDetailHistoryResponseBody {
	s.NextPageCursor = v
	return s
}

func (s *QueryTaskDetailHistoryResponseBody) SetObjects(v []*QueryTaskDetailHistoryResponseBodyObjects) *QueryTaskDetailHistoryResponseBody {
	s.Objects = v
	return s
}

func (s *QueryTaskDetailHistoryResponseBody) SetPageSize(v int32) *QueryTaskDetailHistoryResponseBody {
	s.PageSize = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBody) SetPrePageCursor(v *QueryTaskDetailHistoryResponseBodyPrePageCursor) *QueryTaskDetailHistoryResponseBody {
	s.PrePageCursor = v
	return s
}

func (s *QueryTaskDetailHistoryResponseBody) SetRequestId(v string) *QueryTaskDetailHistoryResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBody) Validate() error {
	if s.CurrentPageCursor != nil {
		if err := s.CurrentPageCursor.Validate(); err != nil {
			return err
		}
	}
	if s.NextPageCursor != nil {
		if err := s.NextPageCursor.Validate(); err != nil {
			return err
		}
	}
	if s.Objects != nil {
		for _, item := range s.Objects {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PrePageCursor != nil {
		if err := s.PrePageCursor.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryTaskDetailHistoryResponseBodyCurrentPageCursor struct {
	// The time when the task was created. The time format varies based on the site and the Lang parameter: for the Chinese site, the format is yyyy-MM-dd HH:mm:ss and the default time zone of the JVM runtime is used; for the international site, if Lang is set to zh, the format is yyyy-MM-dd HH:mm:ss (UTC), and if Lang is set to en or other values, the format is MMM dd, yyyy HH:mm:ss (UTC).
	//
	// example:
	//
	// 2019-07-30 00:00:00
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The domain name.
	//
	// example:
	//
	// example.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The execution result of the task.
	//
	// example:
	//
	// Execution succeeded
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The instance ID of the domain name.
	//
	// example:
	//
	// S1234456789
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The task detail ID.
	//
	// example:
	//
	// 75addb07-28a3-450e-b5ec-2342
	TaskDetailNo *string `json:"TaskDetailNo,omitempty" xml:"TaskDetailNo,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 75addb07-28a3-450e-b5ec-test
	TaskNo *string `json:"TaskNo,omitempty" xml:"TaskNo,omitempty"`
	// The task status. Valid values:
	//
	// - **WAITING_EXECUTE**: pending execution
	//
	// - **EXECUTING**: executing
	//
	// - **EXECUTE_SUCCESS**: succeeded
	//
	// - **EXECUTE_FAILURE**: failed
	//
	// example:
	//
	// EXECUTE_SUCCESS
	TaskStatus *string `json:"TaskStatus,omitempty" xml:"TaskStatus,omitempty"`
	// The task status code. Valid values:
	//
	// - **0**: pending execution
	//
	// - **1**: executing
	//
	// - **2**: succeeded
	//
	// - **3**: failed
	//
	// example:
	//
	// 2
	TaskStatusCode *int32 `json:"TaskStatusCode,omitempty" xml:"TaskStatusCode,omitempty"`
	// The node type. Valid values:
	//
	// - **CHG_HOLDER**: modify registrant information
	//
	// - **CHG_DNS**: modify DNS
	//
	// - **SET_WHOIS_PROTECT**: Settings for privacy protection
	//
	// - **UPDATE_ADMIN_CONTACT**: modify admin contact information
	//
	// - **UPDATE_BILLING_CONTACT**: modify billing contact information
	//
	// - **UPDATE_TECH_CONTACT**: modify tech contact information
	//
	// - **SET_UPDATE_PROHIBITED**: Settings for domain name security lock
	//
	// - **SET_TRANSFER_PROHIBITED**: Settings for the lock to transfer a domain name to another Alibaba Cloud account
	//
	// - **ORDER_ACTIVATE**: create registration order
	//
	// - **ORDER_RENEW**: create renewal order
	//
	// - **ORDER_REDEEM**: create redemption order
	//
	// - **CREATE_DNSHOST**: create DNS host
	//
	// - **UPDATE_DNSHOST**: update DNS host
	//
	// - **SYNC_DNSHOST**: DNS host synchronization
	//
	// example:
	//
	// CHG_DNS
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
	// The description of the task type.
	//
	// example:
	//
	// Modify DNS
	TaskTypeDescription *string `json:"TaskTypeDescription,omitempty" xml:"TaskTypeDescription,omitempty"`
	// The number of retries for the task detail.
	//
	// example:
	//
	// 0
	TryCount *int32 `json:"TryCount,omitempty" xml:"TryCount,omitempty"`
	// The time when the task detail was last executed. The time format varies based on the site and the Lang parameter: for the Chinese site, the format is yyyy-MM-dd HH:mm:ss and the default time zone of the JVM runtime is used; for the international site, if Lang is set to zh, the format is yyyy-MM-dd HH:mm:ss (UTC), and if Lang is set to en or other values, the format is MMM dd, yyyy HH:mm:ss (UTC).
	//
	// example:
	//
	// 2019-07-30 00:00:00
	UpdateTime *string `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s QueryTaskDetailHistoryResponseBodyCurrentPageCursor) String() string {
	return dara.Prettify(s)
}

func (s QueryTaskDetailHistoryResponseBodyCurrentPageCursor) GoString() string {
	return s.String()
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) GetCreateTime() *string {
	return s.CreateTime
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) GetDomainName() *string {
	return s.DomainName
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) GetInstanceId() *string {
	return s.InstanceId
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) GetTaskDetailNo() *string {
	return s.TaskDetailNo
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) GetTaskNo() *string {
	return s.TaskNo
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) GetTaskStatus() *string {
	return s.TaskStatus
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) GetTaskStatusCode() *int32 {
	return s.TaskStatusCode
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) GetTaskType() *string {
	return s.TaskType
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) GetTaskTypeDescription() *string {
	return s.TaskTypeDescription
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) GetTryCount() *int32 {
	return s.TryCount
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) SetCreateTime(v string) *QueryTaskDetailHistoryResponseBodyCurrentPageCursor {
	s.CreateTime = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) SetDomainName(v string) *QueryTaskDetailHistoryResponseBodyCurrentPageCursor {
	s.DomainName = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) SetErrorMsg(v string) *QueryTaskDetailHistoryResponseBodyCurrentPageCursor {
	s.ErrorMsg = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) SetInstanceId(v string) *QueryTaskDetailHistoryResponseBodyCurrentPageCursor {
	s.InstanceId = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) SetTaskDetailNo(v string) *QueryTaskDetailHistoryResponseBodyCurrentPageCursor {
	s.TaskDetailNo = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) SetTaskNo(v string) *QueryTaskDetailHistoryResponseBodyCurrentPageCursor {
	s.TaskNo = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) SetTaskStatus(v string) *QueryTaskDetailHistoryResponseBodyCurrentPageCursor {
	s.TaskStatus = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) SetTaskStatusCode(v int32) *QueryTaskDetailHistoryResponseBodyCurrentPageCursor {
	s.TaskStatusCode = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) SetTaskType(v string) *QueryTaskDetailHistoryResponseBodyCurrentPageCursor {
	s.TaskType = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) SetTaskTypeDescription(v string) *QueryTaskDetailHistoryResponseBodyCurrentPageCursor {
	s.TaskTypeDescription = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) SetTryCount(v int32) *QueryTaskDetailHistoryResponseBodyCurrentPageCursor {
	s.TryCount = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) SetUpdateTime(v string) *QueryTaskDetailHistoryResponseBodyCurrentPageCursor {
	s.UpdateTime = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyCurrentPageCursor) Validate() error {
	return dara.Validate(s)
}

type QueryTaskDetailHistoryResponseBodyNextPageCursor struct {
	// The time when the task was created. The time format varies based on the site and the Lang parameter: for the Chinese site, the format is yyyy-MM-dd HH:mm:ss and the default time zone of the JVM runtime is used; for the international site, if Lang is set to zh, the format is yyyy-MM-dd HH:mm:ss (UTC), and if Lang is set to en or other values, the format is MMM dd, yyyy HH:mm:ss (UTC).
	//
	// example:
	//
	// 2019-07-30 00:00:00
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The domain name.
	//
	// example:
	//
	// example.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The execution result of the task.
	//
	// example:
	//
	// The domain name has an update prohibition lock
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The instance ID of the domain name.
	//
	// example:
	//
	// S1234567890
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The task detail ID.
	//
	// example:
	//
	// 75addb07-28a3-450e-b5ec-2424
	TaskDetailNo *string `json:"TaskDetailNo,omitempty" xml:"TaskDetailNo,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 75addb07-28a3-450e-b5ec-test
	TaskNo *string `json:"TaskNo,omitempty" xml:"TaskNo,omitempty"`
	// The task status. Valid values:
	//
	// - **WAITING_EXECUTE**: pending execution
	//
	// - **EXECUTING**: executing
	//
	// - **EXECUTE_SUCCESS**: succeeded
	//
	// - **EXECUTE_FAILURE**: failed
	//
	// example:
	//
	// EXECUTE_FAILURE
	TaskStatus *string `json:"TaskStatus,omitempty" xml:"TaskStatus,omitempty"`
	// The task status code. Valid values:
	//
	// - **0**: pending execution
	//
	// - **1**: executing
	//
	// - **2**: succeeded
	//
	// - **3**: failed
	//
	// example:
	//
	// 3
	TaskStatusCode *int32 `json:"TaskStatusCode,omitempty" xml:"TaskStatusCode,omitempty"`
	// The node type. Valid values:
	//
	// - **CHG_HOLDER**: modify registrant information
	//
	// - **CHG_DNS**: modify DNS
	//
	// - **SET_WHOIS_PROTECT**: Settings for privacy protection
	//
	// - **UPDATE_ADMIN_CONTACT**: modify admin contact information
	//
	// - **UPDATE_BILLING_CONTACT**: modify billing contact information
	//
	// - **UPDATE_TECH_CONTACT**: modify tech contact information
	//
	// - **SET_UPDATE_PROHIBITED**: Settings for domain name security lock
	//
	// - **SET_TRANSFER_PROHIBITED**: Settings for the lock to transfer a domain name to another Alibaba Cloud account
	//
	// - **ORDER_ACTIVATE**: create registration order
	//
	// - **ORDER_RENEW**: create renewal order
	//
	// - **ORDER_REDEEM**: create redemption order
	//
	// - **CREATE_DNSHOST**: create DNS host
	//
	// - **UPDATE_DNSHOST**: update DNS host
	//
	// - **SYNC_DNSHOST**: DNS host synchronization
	//
	// example:
	//
	// CHG_DNS
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
	// The description of the task type.
	//
	// example:
	//
	// Modify DNS
	TaskTypeDescription *string `json:"TaskTypeDescription,omitempty" xml:"TaskTypeDescription,omitempty"`
	// The number of retries for the task detail.
	//
	// example:
	//
	// 5
	TryCount *int32 `json:"TryCount,omitempty" xml:"TryCount,omitempty"`
	// The time when the task detail was last executed. The time format varies based on the site and the Lang parameter: for the Chinese site, the format is yyyy-MM-dd HH:mm:ss and the default time zone of the JVM runtime is used; for the international site, if Lang is set to zh, the format is yyyy-MM-dd HH:mm:ss (UTC), and if Lang is set to en or other values, the format is MMM dd, yyyy HH:mm:ss (UTC).
	//
	// example:
	//
	// 2019-07-30 00:00:00
	UpdateTime *string `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s QueryTaskDetailHistoryResponseBodyNextPageCursor) String() string {
	return dara.Prettify(s)
}

func (s QueryTaskDetailHistoryResponseBodyNextPageCursor) GoString() string {
	return s.String()
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) GetCreateTime() *string {
	return s.CreateTime
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) GetDomainName() *string {
	return s.DomainName
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) GetInstanceId() *string {
	return s.InstanceId
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) GetTaskDetailNo() *string {
	return s.TaskDetailNo
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) GetTaskNo() *string {
	return s.TaskNo
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) GetTaskStatus() *string {
	return s.TaskStatus
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) GetTaskStatusCode() *int32 {
	return s.TaskStatusCode
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) GetTaskType() *string {
	return s.TaskType
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) GetTaskTypeDescription() *string {
	return s.TaskTypeDescription
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) GetTryCount() *int32 {
	return s.TryCount
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) SetCreateTime(v string) *QueryTaskDetailHistoryResponseBodyNextPageCursor {
	s.CreateTime = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) SetDomainName(v string) *QueryTaskDetailHistoryResponseBodyNextPageCursor {
	s.DomainName = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) SetErrorMsg(v string) *QueryTaskDetailHistoryResponseBodyNextPageCursor {
	s.ErrorMsg = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) SetInstanceId(v string) *QueryTaskDetailHistoryResponseBodyNextPageCursor {
	s.InstanceId = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) SetTaskDetailNo(v string) *QueryTaskDetailHistoryResponseBodyNextPageCursor {
	s.TaskDetailNo = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) SetTaskNo(v string) *QueryTaskDetailHistoryResponseBodyNextPageCursor {
	s.TaskNo = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) SetTaskStatus(v string) *QueryTaskDetailHistoryResponseBodyNextPageCursor {
	s.TaskStatus = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) SetTaskStatusCode(v int32) *QueryTaskDetailHistoryResponseBodyNextPageCursor {
	s.TaskStatusCode = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) SetTaskType(v string) *QueryTaskDetailHistoryResponseBodyNextPageCursor {
	s.TaskType = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) SetTaskTypeDescription(v string) *QueryTaskDetailHistoryResponseBodyNextPageCursor {
	s.TaskTypeDescription = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) SetTryCount(v int32) *QueryTaskDetailHistoryResponseBodyNextPageCursor {
	s.TryCount = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) SetUpdateTime(v string) *QueryTaskDetailHistoryResponseBodyNextPageCursor {
	s.UpdateTime = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyNextPageCursor) Validate() error {
	return dara.Validate(s)
}

type QueryTaskDetailHistoryResponseBodyObjects struct {
	// The time when the task was created. The time format varies based on the site and the Lang parameter: for the Chinese site, the format is yyyy-MM-dd HH:mm:ss and the default time zone of the JVM runtime is used; for the international site, if Lang is set to zh, the format is yyyy-MM-dd HH:mm:ss (UTC), and if Lang is set to en or other values, the format is MMM dd, yyyy HH:mm:ss (UTC).
	//
	// example:
	//
	// 2019-07-30 00:00:00
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The domain name.
	//
	// example:
	//
	// example.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The execution result of the task.
	//
	// example:
	//
	// The domain name has an update prohibition lock
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The instance ID of the domain name.
	//
	// example:
	//
	// S123456789
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The task detail ID.
	//
	// example:
	//
	// 75addb07-28a3-450e-b5ec-4234
	TaskDetailNo *string `json:"TaskDetailNo,omitempty" xml:"TaskDetailNo,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 75addb07-28a3-450e-b5ec-test
	TaskNo *string `json:"TaskNo,omitempty" xml:"TaskNo,omitempty"`
	// The task status. Valid values:
	//
	// - **WAITING_EXECUTE**: pending execution
	//
	// - **EXECUTING**: executing
	//
	// - **EXECUTE_SUCCESS**: succeeded
	//
	// - **EXECUTE_FAILURE**: failed
	//
	// example:
	//
	// EXECUTE_FAILURE
	TaskStatus *string `json:"TaskStatus,omitempty" xml:"TaskStatus,omitempty"`
	// The task status code. Valid values:
	//
	// - **0**: pending execution
	//
	// - **1**: executing
	//
	// - **2**: succeeded
	//
	// - **3**: failed
	//
	// example:
	//
	// 3
	TaskStatusCode *int32 `json:"TaskStatusCode,omitempty" xml:"TaskStatusCode,omitempty"`
	// The node type. Valid values:
	//
	// - **CHG_HOLDER**: modify registrant information
	//
	// - **CHG_DNS**: modify DNS
	//
	// - **SET_WHOIS_PROTECT**: Settings for privacy protection
	//
	// - **UPDATE_ADMIN_CONTACT**: modify admin contact information
	//
	// - **UPDATE_BILLING_CONTACT**: modify billing contact information
	//
	// - **UPDATE_TECH_CONTACT**: modify tech contact information
	//
	// - **SET_UPDATE_PROHIBITED**: Settings for domain name security lock
	//
	// - **SET_TRANSFER_PROHIBITED**: Settings for the lock to transfer a domain name to another Alibaba Cloud account
	//
	// - **ORDER_ACTIVATE**: create registration order
	//
	// - **ORDER_RENEW**: create renewal order
	//
	// - **ORDER_REDEEM**: create redemption order
	//
	// - **CREATE_DNSHOST**: create DNS host
	//
	// - **UPDATE_DNSHOST**: update DNS host
	//
	// - **SYNC_DNSHOST**: DNS host synchronization
	//
	// example:
	//
	// CHG_DNS
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
	// The description of the task type.
	//
	// example:
	//
	// Modify DNS
	TaskTypeDescription *string `json:"TaskTypeDescription,omitempty" xml:"TaskTypeDescription,omitempty"`
	// The number of retries for the task detail.
	//
	// example:
	//
	// 5
	TryCount *int32 `json:"TryCount,omitempty" xml:"TryCount,omitempty"`
	// The time when the task detail was last executed. The time format varies based on the site and the Lang parameter: for the Chinese site, the format is yyyy-MM-dd HH:mm:ss and the default time zone of the JVM runtime is used; for the international site, if Lang is set to zh, the format is yyyy-MM-dd HH:mm:ss (UTC), and if Lang is set to en or other values, the format is MMM dd, yyyy HH:mm:ss (UTC).
	//
	// example:
	//
	// 2019-07-30 00:00:00
	UpdateTime *string `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s QueryTaskDetailHistoryResponseBodyObjects) String() string {
	return dara.Prettify(s)
}

func (s QueryTaskDetailHistoryResponseBodyObjects) GoString() string {
	return s.String()
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) GetCreateTime() *string {
	return s.CreateTime
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) GetDomainName() *string {
	return s.DomainName
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) GetInstanceId() *string {
	return s.InstanceId
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) GetTaskDetailNo() *string {
	return s.TaskDetailNo
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) GetTaskNo() *string {
	return s.TaskNo
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) GetTaskStatus() *string {
	return s.TaskStatus
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) GetTaskStatusCode() *int32 {
	return s.TaskStatusCode
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) GetTaskType() *string {
	return s.TaskType
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) GetTaskTypeDescription() *string {
	return s.TaskTypeDescription
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) GetTryCount() *int32 {
	return s.TryCount
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) SetCreateTime(v string) *QueryTaskDetailHistoryResponseBodyObjects {
	s.CreateTime = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) SetDomainName(v string) *QueryTaskDetailHistoryResponseBodyObjects {
	s.DomainName = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) SetErrorMsg(v string) *QueryTaskDetailHistoryResponseBodyObjects {
	s.ErrorMsg = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) SetInstanceId(v string) *QueryTaskDetailHistoryResponseBodyObjects {
	s.InstanceId = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) SetTaskDetailNo(v string) *QueryTaskDetailHistoryResponseBodyObjects {
	s.TaskDetailNo = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) SetTaskNo(v string) *QueryTaskDetailHistoryResponseBodyObjects {
	s.TaskNo = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) SetTaskStatus(v string) *QueryTaskDetailHistoryResponseBodyObjects {
	s.TaskStatus = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) SetTaskStatusCode(v int32) *QueryTaskDetailHistoryResponseBodyObjects {
	s.TaskStatusCode = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) SetTaskType(v string) *QueryTaskDetailHistoryResponseBodyObjects {
	s.TaskType = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) SetTaskTypeDescription(v string) *QueryTaskDetailHistoryResponseBodyObjects {
	s.TaskTypeDescription = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) SetTryCount(v int32) *QueryTaskDetailHistoryResponseBodyObjects {
	s.TryCount = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) SetUpdateTime(v string) *QueryTaskDetailHistoryResponseBodyObjects {
	s.UpdateTime = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyObjects) Validate() error {
	return dara.Validate(s)
}

type QueryTaskDetailHistoryResponseBodyPrePageCursor struct {
	// The time when the task was created. The time format varies based on the site and the Lang parameter: for the Chinese site, the format is yyyy-MM-dd HH:mm:ss and the default time zone of the JVM runtime is used; for the international site, if Lang is set to zh, the format is yyyy-MM-dd HH:mm:ss (UTC), and if Lang is set to en or other values, the format is MMM dd, yyyy HH:mm:ss (UTC).
	//
	// example:
	//
	// 2019-07-30 00:00:00
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The domain name.
	//
	// example:
	//
	// example.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The execution result of the task.
	//
	// example:
	//
	// The domain name has an update prohibition lock
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The instance ID of the domain name.
	//
	// example:
	//
	// S123456789
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The task detail ID.
	//
	// example:
	//
	// 75addb07-28a3-450e-b5ec-123
	TaskDetailNo *string `json:"TaskDetailNo,omitempty" xml:"TaskDetailNo,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 75addb07-28a3-450e-b5ec-test
	TaskNo *string `json:"TaskNo,omitempty" xml:"TaskNo,omitempty"`
	// The task status. Valid values:
	//
	// - **WAITING_EXECUTE**: pending execution
	//
	// - **EXECUTING**: executing
	//
	// - **EXECUTE_SUCCESS**: succeeded
	//
	// - **EXECUTE_FAILURE**: failed
	//
	// example:
	//
	// EXECUTE_FAILURE
	TaskStatus *string `json:"TaskStatus,omitempty" xml:"TaskStatus,omitempty"`
	// The task status code. Valid values:
	//
	// - **0**: pending execution
	//
	// - **1**: executing
	//
	// - **2**: succeeded
	//
	// - **3**: failed
	//
	// example:
	//
	// 3
	TaskStatusCode *int32 `json:"TaskStatusCode,omitempty" xml:"TaskStatusCode,omitempty"`
	// The node type. Valid values:
	//
	// - **CHG_HOLDER**: modify registrant information
	//
	// - **CHG_DNS**: modify DNS
	//
	// - **SET_WHOIS_PROTECT**: Settings for privacy protection
	//
	// - **UPDATE_ADMIN_CONTACT**: modify admin contact information
	//
	// - **UPDATE_BILLING_CONTACT**: modify billing contact information
	//
	// - **UPDATE_TECH_CONTACT**: modify tech contact information
	//
	// - **SET_UPDATE_PROHIBITED**: Settings for domain name security lock
	//
	// - **SET_TRANSFER_PROHIBITED**: Settings for the lock to transfer a domain name to another Alibaba Cloud account
	//
	// - **ORDER_ACTIVATE**: create registration order
	//
	// - **ORDER_RENEW**: create renewal order
	//
	// - **ORDER_REDEEM**: create redemption order
	//
	// - **CREATE_DNSHOST**: create DNS host
	//
	// - **UPDATE_DNSHOST**: update DNS host
	//
	// - **SYNC_DNSHOST**: DNS host synchronization
	//
	// example:
	//
	// CHG_DNS
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
	// The description of the task type.
	//
	// example:
	//
	// Modify DNS
	TaskTypeDescription *string `json:"TaskTypeDescription,omitempty" xml:"TaskTypeDescription,omitempty"`
	// The number of retries for the task detail.
	//
	// example:
	//
	// 5
	TryCount *int32 `json:"TryCount,omitempty" xml:"TryCount,omitempty"`
	// The time when the task detail was last executed. The time format varies based on the site and the Lang parameter: for the Chinese site, the format is yyyy-MM-dd HH:mm:ss and the default time zone of the JVM runtime is used; for the international site, if Lang is set to zh, the format is yyyy-MM-dd HH:mm:ss (UTC), and if Lang is set to en or other values, the format is MMM dd, yyyy HH:mm:ss (UTC).
	//
	// example:
	//
	// 2019-07-30 00:00:00
	UpdateTime *string `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s QueryTaskDetailHistoryResponseBodyPrePageCursor) String() string {
	return dara.Prettify(s)
}

func (s QueryTaskDetailHistoryResponseBodyPrePageCursor) GoString() string {
	return s.String()
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) GetCreateTime() *string {
	return s.CreateTime
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) GetDomainName() *string {
	return s.DomainName
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) GetInstanceId() *string {
	return s.InstanceId
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) GetTaskDetailNo() *string {
	return s.TaskDetailNo
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) GetTaskNo() *string {
	return s.TaskNo
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) GetTaskStatus() *string {
	return s.TaskStatus
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) GetTaskStatusCode() *int32 {
	return s.TaskStatusCode
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) GetTaskType() *string {
	return s.TaskType
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) GetTaskTypeDescription() *string {
	return s.TaskTypeDescription
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) GetTryCount() *int32 {
	return s.TryCount
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) SetCreateTime(v string) *QueryTaskDetailHistoryResponseBodyPrePageCursor {
	s.CreateTime = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) SetDomainName(v string) *QueryTaskDetailHistoryResponseBodyPrePageCursor {
	s.DomainName = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) SetErrorMsg(v string) *QueryTaskDetailHistoryResponseBodyPrePageCursor {
	s.ErrorMsg = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) SetInstanceId(v string) *QueryTaskDetailHistoryResponseBodyPrePageCursor {
	s.InstanceId = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) SetTaskDetailNo(v string) *QueryTaskDetailHistoryResponseBodyPrePageCursor {
	s.TaskDetailNo = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) SetTaskNo(v string) *QueryTaskDetailHistoryResponseBodyPrePageCursor {
	s.TaskNo = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) SetTaskStatus(v string) *QueryTaskDetailHistoryResponseBodyPrePageCursor {
	s.TaskStatus = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) SetTaskStatusCode(v int32) *QueryTaskDetailHistoryResponseBodyPrePageCursor {
	s.TaskStatusCode = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) SetTaskType(v string) *QueryTaskDetailHistoryResponseBodyPrePageCursor {
	s.TaskType = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) SetTaskTypeDescription(v string) *QueryTaskDetailHistoryResponseBodyPrePageCursor {
	s.TaskTypeDescription = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) SetTryCount(v int32) *QueryTaskDetailHistoryResponseBodyPrePageCursor {
	s.TryCount = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) SetUpdateTime(v string) *QueryTaskDetailHistoryResponseBodyPrePageCursor {
	s.UpdateTime = &v
	return s
}

func (s *QueryTaskDetailHistoryResponseBodyPrePageCursor) Validate() error {
	return dara.Validate(s)
}

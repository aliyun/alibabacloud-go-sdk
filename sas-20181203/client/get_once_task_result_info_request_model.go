// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOnceTaskResultInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetOnceTaskResultInfoRequest
	GetResourceDirectoryAccountId() *int64
	SetTaskId(v string) *GetOnceTaskResultInfoRequest
	GetTaskId() *string
	SetTaskName(v string) *GetOnceTaskResultInfoRequest
	GetTaskName() *string
	SetTaskType(v string) *GetOnceTaskResultInfoRequest
	GetTaskType() *string
}

type GetOnceTaskResultInfoRequest struct {
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 176618589410****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the scan task.
	//
	// This parameter is required.
	//
	// example:
	//
	// 9dfa3a7eb9547781632785b49003****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The node name. Valid values:
	//
	// - **CLIENT_PROBLEM_CHECK**: Client troubleshooting node.
	//
	// - **CLIENT_DEV_OPS**: Cloud O&M node.
	//
	// - **ASSET_SECURITY_CHECK**: Asset collection node.
	//
	// - **ASSETS_COLLECTION**: Asset Fingerprints collection node.
	//
	// - **IMAGE_SCAN**: Container image scan node.
	//
	// - **AI_SECURITY_CHECK**: AI asset synchronization node.
	//
	// - **IDC_PROBE_SCAN**: IDC probe scan node.
	//
	// - **ATTACK_SURFACE_SCAN**: Attack surface border asset scan node.
	//
	// - **ASSET_EXPOSURE_SCAN**: Asset exposure scan node.
	//
	// - **VUL_CHECK_TASK**: Vulnerability scanning node.
	//
	// This parameter is required.
	//
	// example:
	//
	// ASSETS_COLLECTION
	TaskName *string `json:"TaskName,omitempty" xml:"TaskName,omitempty"`
	// The node type. Valid values:
	//
	// - **CLIENT_PROBLEM_CHECK**: Client troubleshooting node.
	//
	// - **CLIENT_DEV_OPS**: Cloud O&M node.
	//
	// - **ASSET_SECURITY_CHECK**: Asset collection node.
	//
	// - **ASSETS_COLLECTION**: Asset Fingerprints collection node.
	//
	// - **IMAGE_SCAN**: Container image scan node.
	//
	// - **AI_SECURITY_CHECK**: AI asset synchronization node.
	//
	// - **IDC_PROBE_SCAN**: IDC probe scan node.
	//
	// - **ATTACK_SURFACE_SCAN**: Attack surface border asset scan node.
	//
	// - **ASSET_EXPOSURE_SCAN**: Asset exposure scan node.
	//
	// - **VUL_CHECK_TASK**: Vulnerability scanning node.
	//
	// This parameter is required.
	//
	// example:
	//
	// ASSETS_COLLECTION
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s GetOnceTaskResultInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOnceTaskResultInfoRequest) GoString() string {
	return s.String()
}

func (s *GetOnceTaskResultInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetOnceTaskResultInfoRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *GetOnceTaskResultInfoRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *GetOnceTaskResultInfoRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *GetOnceTaskResultInfoRequest) SetResourceDirectoryAccountId(v int64) *GetOnceTaskResultInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetOnceTaskResultInfoRequest) SetTaskId(v string) *GetOnceTaskResultInfoRequest {
	s.TaskId = &v
	return s
}

func (s *GetOnceTaskResultInfoRequest) SetTaskName(v string) *GetOnceTaskResultInfoRequest {
	s.TaskName = &v
	return s
}

func (s *GetOnceTaskResultInfoRequest) SetTaskType(v string) *GetOnceTaskResultInfoRequest {
	s.TaskType = &v
	return s
}

func (s *GetOnceTaskResultInfoRequest) Validate() error {
	return dara.Validate(s)
}

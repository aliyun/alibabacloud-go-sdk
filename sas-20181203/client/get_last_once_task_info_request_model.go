// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLastOnceTaskInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetLastOnceTaskInfoRequest
	GetResourceDirectoryAccountId() *int64
	SetSource(v string) *GetLastOnceTaskInfoRequest
	GetSource() *string
	SetTaskName(v string) *GetLastOnceTaskInfoRequest
	GetTaskName() *string
	SetTaskType(v string) *GetLastOnceTaskInfoRequest
	GetTaskType() *string
}

type GetLastOnceTaskInfoRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source of the added task.
	//
	// example:
	//
	// console_batch
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The task name. Valid values:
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
	// - **VUL_CHECK_TASK**: vulnerability scanning node.
	//
	// This parameter is required.
	//
	// example:
	//
	// ASSETS_COLLECTION
	TaskName *string `json:"TaskName,omitempty" xml:"TaskName,omitempty"`
	// The task type. Valid values:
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
	// - **VUL_CHECK_TASK**: vulnerability scanning node.
	//
	// This parameter is required.
	//
	// example:
	//
	// ASSETS_COLLECTION
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s GetLastOnceTaskInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLastOnceTaskInfoRequest) GoString() string {
	return s.String()
}

func (s *GetLastOnceTaskInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetLastOnceTaskInfoRequest) GetSource() *string {
	return s.Source
}

func (s *GetLastOnceTaskInfoRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *GetLastOnceTaskInfoRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *GetLastOnceTaskInfoRequest) SetResourceDirectoryAccountId(v int64) *GetLastOnceTaskInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetLastOnceTaskInfoRequest) SetSource(v string) *GetLastOnceTaskInfoRequest {
	s.Source = &v
	return s
}

func (s *GetLastOnceTaskInfoRequest) SetTaskName(v string) *GetLastOnceTaskInfoRequest {
	s.TaskName = &v
	return s
}

func (s *GetLastOnceTaskInfoRequest) SetTaskType(v string) *GetLastOnceTaskInfoRequest {
	s.TaskType = &v
	return s
}

func (s *GetLastOnceTaskInfoRequest) Validate() error {
	return dara.Validate(s)
}

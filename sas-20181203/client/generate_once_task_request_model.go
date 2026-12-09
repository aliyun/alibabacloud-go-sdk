// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateOnceTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetParam(v string) *GenerateOnceTaskRequest
	GetParam() *string
	SetResourceDirectoryAccountId(v int64) *GenerateOnceTaskRequest
	GetResourceDirectoryAccountId() *int64
	SetSource(v string) *GenerateOnceTaskRequest
	GetSource() *string
	SetTaskName(v string) *GenerateOnceTaskRequest
	GetTaskName() *string
	SetTaskType(v string) *GenerateOnceTaskRequest
	GetTaskType() *string
}

type GenerateOnceTaskRequest struct {
	// The extended information field.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"mode":1,"problemType":"offline","uuids":"inet-795dcad1-360f-49d2-b01e-b7da7f1c****"}
	Param *string `json:"Param,omitempty" xml:"Param,omitempty"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 176618589410****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source of the task.
	//
	// example:
	//
	// Manual
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The node name. Valid values:
	//
	// - **CLIENT_PROBLEM_CHECK**: client troubleshooting node
	//
	// - **CLIENT_DEV_OPS**: cloud O&M node
	//
	// - **ASSET_SECURITY_CHECK**: asset collection node
	//
	// - **ASSETS_COLLECTION**: Asset Fingerprints collection node
	//
	// - **IMAGE_SCAN**: container image scan node
	//
	// - **AI_SECURITY_CHECK**: AI asset synchronization node
	//
	// - **IDC_PROBE_SCAN**: IDC probe scan node
	//
	// - **ATTACK_SURFACE_SCAN**: attack surface border asset scan node
	//
	// - **ASSET_EXPOSURE_SCAN**: asset exposure scan node
	//
	// - **VUL_CHECK_TASK**: vulnerability scanning node
	//
	// This parameter is required.
	//
	// example:
	//
	// CLIENT_PROBLEM_CHECK
	TaskName *string `json:"TaskName,omitempty" xml:"TaskName,omitempty"`
	// The node type. Valid values:
	//
	// - **CLIENT_PROBLEM_CHECK**: client troubleshooting node
	//
	// - **CLIENT_DEV_OPS**: cloud O&M node
	//
	// - **ASSET_SECURITY_CHECK**: asset collection node
	//
	// - **ASSETS_COLLECTION**: Asset Fingerprints collection node
	//
	// - **IMAGE_SCAN**: container image scan node
	//
	// - **AI_SECURITY_CHECK**: AI asset synchronization node
	//
	// - **IDC_PROBE_SCAN**: IDC probe scan node
	//
	// - **ATTACK_SURFACE_SCAN**: attack surface border asset scan node
	//
	// - **ASSET_EXPOSURE_SCAN**: asset exposure scan node
	//
	// - **VUL_CHECK_TASK**: vulnerability scanning node
	//
	// This parameter is required.
	//
	// example:
	//
	// CLIENT_PROBLEM_CHECK
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s GenerateOnceTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s GenerateOnceTaskRequest) GoString() string {
	return s.String()
}

func (s *GenerateOnceTaskRequest) GetParam() *string {
	return s.Param
}

func (s *GenerateOnceTaskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GenerateOnceTaskRequest) GetSource() *string {
	return s.Source
}

func (s *GenerateOnceTaskRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *GenerateOnceTaskRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *GenerateOnceTaskRequest) SetParam(v string) *GenerateOnceTaskRequest {
	s.Param = &v
	return s
}

func (s *GenerateOnceTaskRequest) SetResourceDirectoryAccountId(v int64) *GenerateOnceTaskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GenerateOnceTaskRequest) SetSource(v string) *GenerateOnceTaskRequest {
	s.Source = &v
	return s
}

func (s *GenerateOnceTaskRequest) SetTaskName(v string) *GenerateOnceTaskRequest {
	s.TaskName = &v
	return s
}

func (s *GenerateOnceTaskRequest) SetTaskType(v string) *GenerateOnceTaskRequest {
	s.TaskType = &v
	return s
}

func (s *GenerateOnceTaskRequest) Validate() error {
	return dara.Validate(s)
}

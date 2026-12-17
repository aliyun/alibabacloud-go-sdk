// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperateCommonTargetConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFieldName(v string) *OperateCommonTargetConfigRequest
	GetFieldName() *string
	SetFieldValue(v string) *OperateCommonTargetConfigRequest
	GetFieldValue() *string
	SetResourceDirectoryAccountId(v int64) *OperateCommonTargetConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *OperateCommonTargetConfigRequest
	GetSourceIp() *string
	SetTargetOperations(v string) *OperateCommonTargetConfigRequest
	GetTargetOperations() *string
	SetTargetType(v string) *OperateCommonTargetConfigRequest
	GetTargetType() *string
	SetType(v string) *OperateCommonTargetConfigRequest
	GetType() *string
}

type OperateCommonTargetConfigRequest struct {
	// The target type of the image switch. Valid values:
	//
	// - **repoName**: the name of the repository
	//
	// - **repoNamespace**: the namespace of the repository
	//
	// example:
	//
	// repoName
	FieldName *string `json:"FieldName,omitempty" xml:"FieldName,omitempty"`
	// The name of the repository or the namespace of the repository.
	//
	// example:
	//
	// cafcmc-dev
	FieldValue *string `json:"FieldValue,omitempty" xml:"FieldValue,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 182.92.XXX.XXX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The parameters for configuring proactive defense for the server. This includes the following parameters:
	//
	// - **targetType**: the dimension of the defense configuration. Currently, only the UUID dimension is supported. Set the value to **uuid**.
	//
	// - **target**: the UUID of the server for which you want to configure the defense settings.
	//
	// - **flag**: specifies whether to enable or disable proactive defense for the server. Set the value to **add*	- to enable the feature or **del*	- to disable the feature.
	//
	// This parameter is required.
	//
	// example:
	//
	// [
	//
	//       {
	//
	//             "targetType": "uuid",
	//
	//             "target": "f329a044-6a2f-49a0-9d33-352f6c1d****",
	//
	//             "flag": "del"
	//
	//       }
	//
	// ]
	TargetOperations *string `json:"TargetOperations,omitempty" xml:"TargetOperations,omitempty"`
	// The target asset type. Valid values:
	//
	// - **uuid**: the UUID of the server
	//
	// - **Cluster**: the ID of the cluster
	//
	// - **image_repo**: the name of the image repository
	//
	// example:
	//
	// uuid
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
	// The switch type. Valid values:
	//
	// - **alidetect-scan-enable**: local file detection performed only locally
	//
	// - **ACTION-TRIAL-PERMISSION**: ActionTrail data delivery
	//
	// - **alidetect**: local file detection engine
	//
	// - **container_prevent_escape**: container escape prevention
	//
	// - **image_repo**: image repository scanning
	//
	// - **proc_filter_switch**: log filtering
	//
	// - **agentless**: agentless detection
	//
	// - **rasp**: application protection
	//
	// - **sensitiveFile**: sensitive information scanning
	//
	// - **aliscriptengine**: deep detection engine
	//
	// - **containerNetwork**: container visualization
	//
	// This parameter is required.
	//
	// example:
	//
	// alidetect
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s OperateCommonTargetConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s OperateCommonTargetConfigRequest) GoString() string {
	return s.String()
}

func (s *OperateCommonTargetConfigRequest) GetFieldName() *string {
	return s.FieldName
}

func (s *OperateCommonTargetConfigRequest) GetFieldValue() *string {
	return s.FieldValue
}

func (s *OperateCommonTargetConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *OperateCommonTargetConfigRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *OperateCommonTargetConfigRequest) GetTargetOperations() *string {
	return s.TargetOperations
}

func (s *OperateCommonTargetConfigRequest) GetTargetType() *string {
	return s.TargetType
}

func (s *OperateCommonTargetConfigRequest) GetType() *string {
	return s.Type
}

func (s *OperateCommonTargetConfigRequest) SetFieldName(v string) *OperateCommonTargetConfigRequest {
	s.FieldName = &v
	return s
}

func (s *OperateCommonTargetConfigRequest) SetFieldValue(v string) *OperateCommonTargetConfigRequest {
	s.FieldValue = &v
	return s
}

func (s *OperateCommonTargetConfigRequest) SetResourceDirectoryAccountId(v int64) *OperateCommonTargetConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *OperateCommonTargetConfigRequest) SetSourceIp(v string) *OperateCommonTargetConfigRequest {
	s.SourceIp = &v
	return s
}

func (s *OperateCommonTargetConfigRequest) SetTargetOperations(v string) *OperateCommonTargetConfigRequest {
	s.TargetOperations = &v
	return s
}

func (s *OperateCommonTargetConfigRequest) SetTargetType(v string) *OperateCommonTargetConfigRequest {
	s.TargetType = &v
	return s
}

func (s *OperateCommonTargetConfigRequest) SetType(v string) *OperateCommonTargetConfigRequest {
	s.Type = &v
	return s
}

func (s *OperateCommonTargetConfigRequest) Validate() error {
	return dara.Validate(s)
}

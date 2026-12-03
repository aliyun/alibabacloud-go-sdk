// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkspaceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateWorkspaceShrinkRequest
	GetClientToken() *string
	SetCustomerVSwitchIdsShrink(v string) *CreateWorkspaceShrinkRequest
	GetCustomerVSwitchIdsShrink() *string
	SetCustomerVpcId(v string) *CreateWorkspaceShrinkRequest
	GetCustomerVpcId() *string
	SetCustomerVpcRegion(v string) *CreateWorkspaceShrinkRequest
	GetCustomerVpcRegion() *string
	SetDescription(v string) *CreateWorkspaceShrinkRequest
	GetDescription() *string
	SetName(v string) *CreateWorkspaceShrinkRequest
	GetName() *string
	SetProbeTargetsShrink(v string) *CreateWorkspaceShrinkRequest
	GetProbeTargetsShrink() *string
	SetSecurityGroupHintIdsShrink(v string) *CreateWorkspaceShrinkRequest
	GetSecurityGroupHintIdsShrink() *string
	SetTestSubnetMode(v string) *CreateWorkspaceShrinkRequest
	GetTestSubnetMode() *string
}

type CreateWorkspaceShrinkRequest struct {
	// 客户端生成的幂等标识。同一次操作重试时复用原值。
	//
	// This parameter is required.
	//
	// example:
	//
	// login-regression-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// 客户V交换机 ID 列表。
	CustomerVSwitchIdsShrink *string `json:"CustomerVSwitchIds,omitempty" xml:"CustomerVSwitchIds,omitempty"`
	// 客户VPC ID。
	//
	// example:
	//
	// vpc-bp1example00000000001
	CustomerVpcId *string `json:"CustomerVpcId,omitempty" xml:"CustomerVpcId,omitempty"`
	// 客户VPC地域。
	//
	// example:
	//
	// cn-hangzhou
	CustomerVpcRegion *string `json:"CustomerVpcRegion,omitempty" xml:"CustomerVpcRegion,omitempty"`
	// 对该条目内容或用途的说明。
	//
	// example:
	//
	// 验证测试环境中的登录功能
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// 名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 登录回归
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 探测目标列表。
	ProbeTargetsShrink *string `json:"ProbeTargets,omitempty" xml:"ProbeTargets,omitempty"`
	// 安全分组提示 ID 列表。
	SecurityGroupHintIdsShrink *string `json:"SecurityGroupHintIds,omitempty" xml:"SecurityGroupHintIds,omitempty"`
	// 测试子网模式。
	//
	// example:
	//
	// SELECTED
	TestSubnetMode *string `json:"TestSubnetMode,omitempty" xml:"TestSubnetMode,omitempty"`
}

func (s CreateWorkspaceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateWorkspaceShrinkRequest) GetCustomerVSwitchIdsShrink() *string {
	return s.CustomerVSwitchIdsShrink
}

func (s *CreateWorkspaceShrinkRequest) GetCustomerVpcId() *string {
	return s.CustomerVpcId
}

func (s *CreateWorkspaceShrinkRequest) GetCustomerVpcRegion() *string {
	return s.CustomerVpcRegion
}

func (s *CreateWorkspaceShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateWorkspaceShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreateWorkspaceShrinkRequest) GetProbeTargetsShrink() *string {
	return s.ProbeTargetsShrink
}

func (s *CreateWorkspaceShrinkRequest) GetSecurityGroupHintIdsShrink() *string {
	return s.SecurityGroupHintIdsShrink
}

func (s *CreateWorkspaceShrinkRequest) GetTestSubnetMode() *string {
	return s.TestSubnetMode
}

func (s *CreateWorkspaceShrinkRequest) SetClientToken(v string) *CreateWorkspaceShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateWorkspaceShrinkRequest) SetCustomerVSwitchIdsShrink(v string) *CreateWorkspaceShrinkRequest {
	s.CustomerVSwitchIdsShrink = &v
	return s
}

func (s *CreateWorkspaceShrinkRequest) SetCustomerVpcId(v string) *CreateWorkspaceShrinkRequest {
	s.CustomerVpcId = &v
	return s
}

func (s *CreateWorkspaceShrinkRequest) SetCustomerVpcRegion(v string) *CreateWorkspaceShrinkRequest {
	s.CustomerVpcRegion = &v
	return s
}

func (s *CreateWorkspaceShrinkRequest) SetDescription(v string) *CreateWorkspaceShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateWorkspaceShrinkRequest) SetName(v string) *CreateWorkspaceShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateWorkspaceShrinkRequest) SetProbeTargetsShrink(v string) *CreateWorkspaceShrinkRequest {
	s.ProbeTargetsShrink = &v
	return s
}

func (s *CreateWorkspaceShrinkRequest) SetSecurityGroupHintIdsShrink(v string) *CreateWorkspaceShrinkRequest {
	s.SecurityGroupHintIdsShrink = &v
	return s
}

func (s *CreateWorkspaceShrinkRequest) SetTestSubnetMode(v string) *CreateWorkspaceShrinkRequest {
	s.TestSubnetMode = &v
	return s
}

func (s *CreateWorkspaceShrinkRequest) Validate() error {
	return dara.Validate(s)
}

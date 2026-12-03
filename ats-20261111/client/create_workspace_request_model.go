// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkspaceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateWorkspaceRequest
	GetClientToken() *string
	SetCustomerVSwitchIds(v []*string) *CreateWorkspaceRequest
	GetCustomerVSwitchIds() []*string
	SetCustomerVpcId(v string) *CreateWorkspaceRequest
	GetCustomerVpcId() *string
	SetCustomerVpcRegion(v string) *CreateWorkspaceRequest
	GetCustomerVpcRegion() *string
	SetDescription(v string) *CreateWorkspaceRequest
	GetDescription() *string
	SetName(v string) *CreateWorkspaceRequest
	GetName() *string
	SetProbeTargets(v []*CreateWorkspaceRequestProbeTargets) *CreateWorkspaceRequest
	GetProbeTargets() []*CreateWorkspaceRequestProbeTargets
	SetSecurityGroupHintIds(v []*string) *CreateWorkspaceRequest
	GetSecurityGroupHintIds() []*string
	SetTestSubnetMode(v string) *CreateWorkspaceRequest
	GetTestSubnetMode() *string
}

type CreateWorkspaceRequest struct {
	// 客户端生成的幂等标识。同一次操作重试时复用原值。
	//
	// This parameter is required.
	//
	// example:
	//
	// login-regression-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// 客户V交换机 ID 列表。
	CustomerVSwitchIds []*string `json:"CustomerVSwitchIds,omitempty" xml:"CustomerVSwitchIds,omitempty" type:"Repeated"`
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
	ProbeTargets []*CreateWorkspaceRequestProbeTargets `json:"ProbeTargets,omitempty" xml:"ProbeTargets,omitempty" type:"Repeated"`
	// 安全分组提示 ID 列表。
	SecurityGroupHintIds []*string `json:"SecurityGroupHintIds,omitempty" xml:"SecurityGroupHintIds,omitempty" type:"Repeated"`
	// 测试子网模式。
	//
	// example:
	//
	// SELECTED
	TestSubnetMode *string `json:"TestSubnetMode,omitempty" xml:"TestSubnetMode,omitempty"`
}

func (s CreateWorkspaceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceRequest) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateWorkspaceRequest) GetCustomerVSwitchIds() []*string {
	return s.CustomerVSwitchIds
}

func (s *CreateWorkspaceRequest) GetCustomerVpcId() *string {
	return s.CustomerVpcId
}

func (s *CreateWorkspaceRequest) GetCustomerVpcRegion() *string {
	return s.CustomerVpcRegion
}

func (s *CreateWorkspaceRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateWorkspaceRequest) GetName() *string {
	return s.Name
}

func (s *CreateWorkspaceRequest) GetProbeTargets() []*CreateWorkspaceRequestProbeTargets {
	return s.ProbeTargets
}

func (s *CreateWorkspaceRequest) GetSecurityGroupHintIds() []*string {
	return s.SecurityGroupHintIds
}

func (s *CreateWorkspaceRequest) GetTestSubnetMode() *string {
	return s.TestSubnetMode
}

func (s *CreateWorkspaceRequest) SetClientToken(v string) *CreateWorkspaceRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateWorkspaceRequest) SetCustomerVSwitchIds(v []*string) *CreateWorkspaceRequest {
	s.CustomerVSwitchIds = v
	return s
}

func (s *CreateWorkspaceRequest) SetCustomerVpcId(v string) *CreateWorkspaceRequest {
	s.CustomerVpcId = &v
	return s
}

func (s *CreateWorkspaceRequest) SetCustomerVpcRegion(v string) *CreateWorkspaceRequest {
	s.CustomerVpcRegion = &v
	return s
}

func (s *CreateWorkspaceRequest) SetDescription(v string) *CreateWorkspaceRequest {
	s.Description = &v
	return s
}

func (s *CreateWorkspaceRequest) SetName(v string) *CreateWorkspaceRequest {
	s.Name = &v
	return s
}

func (s *CreateWorkspaceRequest) SetProbeTargets(v []*CreateWorkspaceRequestProbeTargets) *CreateWorkspaceRequest {
	s.ProbeTargets = v
	return s
}

func (s *CreateWorkspaceRequest) SetSecurityGroupHintIds(v []*string) *CreateWorkspaceRequest {
	s.SecurityGroupHintIds = v
	return s
}

func (s *CreateWorkspaceRequest) SetTestSubnetMode(v string) *CreateWorkspaceRequest {
	s.TestSubnetMode = &v
	return s
}

func (s *CreateWorkspaceRequest) Validate() error {
	if s.ProbeTargets != nil {
		for _, item := range s.ProbeTargets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateWorkspaceRequestProbeTargets struct {
	// 地址。
	//
	// This parameter is required.
	//
	// example:
	//
	// app.example.com
	Address *string `json:"Address,omitempty" xml:"Address,omitempty"`
	// TCP 探测的目标端口。
	//
	// This parameter is required.
	//
	// example:
	//
	// 443
	Port *int64 `json:"Port,omitempty" xml:"Port,omitempty"`
}

func (s CreateWorkspaceRequestProbeTargets) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceRequestProbeTargets) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceRequestProbeTargets) GetAddress() *string {
	return s.Address
}

func (s *CreateWorkspaceRequestProbeTargets) GetPort() *int64 {
	return s.Port
}

func (s *CreateWorkspaceRequestProbeTargets) SetAddress(v string) *CreateWorkspaceRequestProbeTargets {
	s.Address = &v
	return s
}

func (s *CreateWorkspaceRequestProbeTargets) SetPort(v int64) *CreateWorkspaceRequestProbeTargets {
	s.Port = &v
	return s
}

func (s *CreateWorkspaceRequestProbeTargets) Validate() error {
	return dara.Validate(s)
}

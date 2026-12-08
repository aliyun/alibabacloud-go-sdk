// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartComputeInstanceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *StartComputeInstanceShrinkRequest
	GetInstanceId() *string
	SetInstanceName(v string) *StartComputeInstanceShrinkRequest
	GetInstanceName() *string
	SetRegionId(v string) *StartComputeInstanceShrinkRequest
	GetRegionId() *string
	SetSecurityGroup(v string) *StartComputeInstanceShrinkRequest
	GetSecurityGroup() *string
	SetVSwitchIdsShrink(v string) *StartComputeInstanceShrinkRequest
	GetVSwitchIdsShrink() *string
	SetVpcId(v string) *StartComputeInstanceShrinkRequest
	GetVpcId() *string
}

type StartComputeInstanceShrinkRequest struct {
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// alikafka_streaming-cn-pe333xxxxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the compute instance.
	//
	// example:
	//
	// streaming-prod
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the existing security group for the stream compute instance. The security group must belong to the selected VPC. If this parameter is not specified, the system creates a default security group for the instance.
	//
	// example:
	//
	// sg-bp1a2b3c4d5e6f7g8h9i
	SecurityGroup *string `json:"SecurityGroup,omitempty" xml:"SecurityGroup,omitempty"`
	// The list of vSwitch IDs.
	//
	// This parameter is required.
	VSwitchIdsShrink *string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty"`
	// The ID of the VPC where the instance is deployed.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-bp1abcdefg
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s StartComputeInstanceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s StartComputeInstanceShrinkRequest) GoString() string {
	return s.String()
}

func (s *StartComputeInstanceShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *StartComputeInstanceShrinkRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *StartComputeInstanceShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *StartComputeInstanceShrinkRequest) GetSecurityGroup() *string {
	return s.SecurityGroup
}

func (s *StartComputeInstanceShrinkRequest) GetVSwitchIdsShrink() *string {
	return s.VSwitchIdsShrink
}

func (s *StartComputeInstanceShrinkRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *StartComputeInstanceShrinkRequest) SetInstanceId(v string) *StartComputeInstanceShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *StartComputeInstanceShrinkRequest) SetInstanceName(v string) *StartComputeInstanceShrinkRequest {
	s.InstanceName = &v
	return s
}

func (s *StartComputeInstanceShrinkRequest) SetRegionId(v string) *StartComputeInstanceShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *StartComputeInstanceShrinkRequest) SetSecurityGroup(v string) *StartComputeInstanceShrinkRequest {
	s.SecurityGroup = &v
	return s
}

func (s *StartComputeInstanceShrinkRequest) SetVSwitchIdsShrink(v string) *StartComputeInstanceShrinkRequest {
	s.VSwitchIdsShrink = &v
	return s
}

func (s *StartComputeInstanceShrinkRequest) SetVpcId(v string) *StartComputeInstanceShrinkRequest {
	s.VpcId = &v
	return s
}

func (s *StartComputeInstanceShrinkRequest) Validate() error {
	return dara.Validate(s)
}

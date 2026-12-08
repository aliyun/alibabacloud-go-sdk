// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartComputeInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *StartComputeInstanceRequest
	GetInstanceId() *string
	SetInstanceName(v string) *StartComputeInstanceRequest
	GetInstanceName() *string
	SetRegionId(v string) *StartComputeInstanceRequest
	GetRegionId() *string
	SetSecurityGroup(v string) *StartComputeInstanceRequest
	GetSecurityGroup() *string
	SetVSwitchIds(v []*string) *StartComputeInstanceRequest
	GetVSwitchIds() []*string
	SetVpcId(v string) *StartComputeInstanceRequest
	GetVpcId() *string
}

type StartComputeInstanceRequest struct {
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
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
	// The ID of the VPC where the instance is deployed.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-bp1abcdefg
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s StartComputeInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s StartComputeInstanceRequest) GoString() string {
	return s.String()
}

func (s *StartComputeInstanceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *StartComputeInstanceRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *StartComputeInstanceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *StartComputeInstanceRequest) GetSecurityGroup() *string {
	return s.SecurityGroup
}

func (s *StartComputeInstanceRequest) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *StartComputeInstanceRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *StartComputeInstanceRequest) SetInstanceId(v string) *StartComputeInstanceRequest {
	s.InstanceId = &v
	return s
}

func (s *StartComputeInstanceRequest) SetInstanceName(v string) *StartComputeInstanceRequest {
	s.InstanceName = &v
	return s
}

func (s *StartComputeInstanceRequest) SetRegionId(v string) *StartComputeInstanceRequest {
	s.RegionId = &v
	return s
}

func (s *StartComputeInstanceRequest) SetSecurityGroup(v string) *StartComputeInstanceRequest {
	s.SecurityGroup = &v
	return s
}

func (s *StartComputeInstanceRequest) SetVSwitchIds(v []*string) *StartComputeInstanceRequest {
	s.VSwitchIds = v
	return s
}

func (s *StartComputeInstanceRequest) SetVpcId(v string) *StartComputeInstanceRequest {
	s.VpcId = &v
	return s
}

func (s *StartComputeInstanceRequest) Validate() error {
	return dara.Validate(s)
}

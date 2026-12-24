// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddVpcHoneyPotRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *AddVpcHoneyPotRequest
	GetResourceDirectoryAccountId() *int64
	SetVpcId(v string) *AddVpcHoneyPotRequest
	GetVpcId() *string
}

type AddVpcHoneyPotRequest struct {
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the VPC where the cloud honeypot is created.
	//
	// > You can call the [DescribeVpcList](~~DescribeVpcList~~) operation to obtain the VPC ID from the InstanceId response parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-p0w5fgkfsl5a6791q****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s AddVpcHoneyPotRequest) String() string {
	return dara.Prettify(s)
}

func (s AddVpcHoneyPotRequest) GoString() string {
	return s.String()
}

func (s *AddVpcHoneyPotRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *AddVpcHoneyPotRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *AddVpcHoneyPotRequest) SetResourceDirectoryAccountId(v int64) *AddVpcHoneyPotRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *AddVpcHoneyPotRequest) SetVpcId(v string) *AddVpcHoneyPotRequest {
	s.VpcId = &v
	return s
}

func (s *AddVpcHoneyPotRequest) Validate() error {
	return dara.Validate(s)
}

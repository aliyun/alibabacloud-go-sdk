// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteVpcHoneyPotRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DeleteVpcHoneyPotRequest
	GetResourceDirectoryAccountId() *int64
	SetVpcId(v string) *DeleteVpcHoneyPotRequest
	GetVpcId() *string
}

type DeleteVpcHoneyPotRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The VPC ID of the honeypot instance to delete.
	//
	// > You can call the [DescribeVpcHoneyPotList](~~DescribeVpcHoneyPotList~~) operation to retrieve the VPC ID of the honeypot instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-d7o009q63fqy21r8u****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s DeleteVpcHoneyPotRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteVpcHoneyPotRequest) GoString() string {
	return s.String()
}

func (s *DeleteVpcHoneyPotRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteVpcHoneyPotRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *DeleteVpcHoneyPotRequest) SetResourceDirectoryAccountId(v int64) *DeleteVpcHoneyPotRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteVpcHoneyPotRequest) SetVpcId(v string) *DeleteVpcHoneyPotRequest {
	s.VpcId = &v
	return s
}

func (s *DeleteVpcHoneyPotRequest) Validate() error {
	return dara.Validate(s)
}

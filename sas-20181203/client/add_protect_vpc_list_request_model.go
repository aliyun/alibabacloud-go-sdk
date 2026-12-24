// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddProtectVpcListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddVpcInstanceIdList(v string) *AddProtectVpcListRequest
	GetAddVpcInstanceIdList() *string
	SetDelVpcInstanceIdList(v string) *AddProtectVpcListRequest
	GetDelVpcInstanceIdList() *string
	SetResourceDirectoryAccountId(v int64) *AddProtectVpcListRequest
	GetResourceDirectoryAccountId() *int64
}

type AddProtectVpcListRequest struct {
	// The list of VPC-connected instance IDs to add.
	//
	// > Call the [DescribeVpcList](~~DescribeVpcList~~) operation to obtain this parameter.
	//
	// example:
	//
	// ["vpc-bp1vnpgotyzay6p5i****","vpc-bp1vnpgotyzay6p5i****"]
	AddVpcInstanceIdList *string `json:"AddVpcInstanceIdList,omitempty" xml:"AddVpcInstanceIdList,omitempty"`
	// The list of VPC-connected instance IDs to delete.
	//
	// > Call the [DescribeVpcList](~~DescribeVpcList~~) operation to obtain this parameter.
	//
	// example:
	//
	// ["vpc-bp1vnpgotyzay6p5i****","vpc-bp1vnpgotyzay6p5i****"]
	DelVpcInstanceIdList *string `json:"DelVpcInstanceIdList,omitempty" xml:"DelVpcInstanceIdList,omitempty"`
	// The ID of the member account in the resource folder (Alibaba Cloud account).
	//
	// > Call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s AddProtectVpcListRequest) String() string {
	return dara.Prettify(s)
}

func (s AddProtectVpcListRequest) GoString() string {
	return s.String()
}

func (s *AddProtectVpcListRequest) GetAddVpcInstanceIdList() *string {
	return s.AddVpcInstanceIdList
}

func (s *AddProtectVpcListRequest) GetDelVpcInstanceIdList() *string {
	return s.DelVpcInstanceIdList
}

func (s *AddProtectVpcListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *AddProtectVpcListRequest) SetAddVpcInstanceIdList(v string) *AddProtectVpcListRequest {
	s.AddVpcInstanceIdList = &v
	return s
}

func (s *AddProtectVpcListRequest) SetDelVpcInstanceIdList(v string) *AddProtectVpcListRequest {
	s.DelVpcInstanceIdList = &v
	return s
}

func (s *AddProtectVpcListRequest) SetResourceDirectoryAccountId(v int64) *AddProtectVpcListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *AddProtectVpcListRequest) Validate() error {
	return dara.Validate(s)
}

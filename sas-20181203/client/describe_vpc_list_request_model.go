// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVpcListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeVpcListRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeVpcListRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeVpcListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVpcListRequest) GoString() string {
	return s.String()
}

func (s *DescribeVpcListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeVpcListRequest) SetResourceDirectoryAccountId(v int64) *DescribeVpcListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeVpcListRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVendorListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeVendorListRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeVendorListRequest struct {
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeVendorListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVendorListRequest) GoString() string {
	return s.String()
}

func (s *DescribeVendorListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeVendorListRequest) SetResourceDirectoryAccountId(v int64) *DescribeVendorListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeVendorListRequest) Validate() error {
	return dara.Validate(s)
}

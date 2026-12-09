// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCanTrySasRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeCanTrySasRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeCanTrySasRequest struct {
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeCanTrySasRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCanTrySasRequest) GoString() string {
	return s.String()
}

func (s *DescribeCanTrySasRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeCanTrySasRequest) SetResourceDirectoryAccountId(v int64) *DescribeCanTrySasRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeCanTrySasRequest) Validate() error {
	return dara.Validate(s)
}

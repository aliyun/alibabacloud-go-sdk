// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUniSupportRegionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeUniSupportRegionRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeUniSupportRegionRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeUniSupportRegionRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeUniSupportRegionRequest) GoString() string {
	return s.String()
}

func (s *DescribeUniSupportRegionRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeUniSupportRegionRequest) SetResourceDirectoryAccountId(v int64) *DescribeUniSupportRegionRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeUniSupportRegionRequest) Validate() error {
	return dara.Validate(s)
}

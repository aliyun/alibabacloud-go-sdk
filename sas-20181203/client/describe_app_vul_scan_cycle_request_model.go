// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAppVulScanCycleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v string) *DescribeAppVulScanCycleRequest
	GetResourceDirectoryAccountId() *string
}

type DescribeAppVulScanCycleRequest struct {
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeAppVulScanCycleRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAppVulScanCycleRequest) GoString() string {
	return s.String()
}

func (s *DescribeAppVulScanCycleRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeAppVulScanCycleRequest) SetResourceDirectoryAccountId(v string) *DescribeAppVulScanCycleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeAppVulScanCycleRequest) Validate() error {
	return dara.Validate(s)
}

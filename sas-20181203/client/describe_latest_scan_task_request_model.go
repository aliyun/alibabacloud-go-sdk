// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLatestScanTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeLatestScanTaskRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeLatestScanTaskRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeLatestScanTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeLatestScanTaskRequest) GoString() string {
	return s.String()
}

func (s *DescribeLatestScanTaskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeLatestScanTaskRequest) SetResourceDirectoryAccountId(v int64) *DescribeLatestScanTaskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeLatestScanTaskRequest) Validate() error {
	return dara.Validate(s)
}

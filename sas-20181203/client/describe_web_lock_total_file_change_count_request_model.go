// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebLockTotalFileChangeCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeWebLockTotalFileChangeCountRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeWebLockTotalFileChangeCountRequest struct {
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeWebLockTotalFileChangeCountRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebLockTotalFileChangeCountRequest) GoString() string {
	return s.String()
}

func (s *DescribeWebLockTotalFileChangeCountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeWebLockTotalFileChangeCountRequest) SetResourceDirectoryAccountId(v int64) *DescribeWebLockTotalFileChangeCountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeWebLockTotalFileChangeCountRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebLockInclusiveFileTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeWebLockInclusiveFileTypeRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeWebLockInclusiveFileTypeRequest struct {
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeWebLockInclusiveFileTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebLockInclusiveFileTypeRequest) GoString() string {
	return s.String()
}

func (s *DescribeWebLockInclusiveFileTypeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeWebLockInclusiveFileTypeRequest) SetResourceDirectoryAccountId(v int64) *DescribeWebLockInclusiveFileTypeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeWebLockInclusiveFileTypeRequest) Validate() error {
	return dara.Validate(s)
}

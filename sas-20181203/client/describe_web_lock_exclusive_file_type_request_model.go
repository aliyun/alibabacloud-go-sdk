// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebLockExclusiveFileTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeWebLockExclusiveFileTypeRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeWebLockExclusiveFileTypeRequest struct {
	// The ID of the member account in the resource directory, which is an Alibaba Cloud account.
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeWebLockExclusiveFileTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebLockExclusiveFileTypeRequest) GoString() string {
	return s.String()
}

func (s *DescribeWebLockExclusiveFileTypeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeWebLockExclusiveFileTypeRequest) SetResourceDirectoryAccountId(v int64) *DescribeWebLockExclusiveFileTypeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeWebLockExclusiveFileTypeRequest) Validate() error {
	return dara.Validate(s)
}

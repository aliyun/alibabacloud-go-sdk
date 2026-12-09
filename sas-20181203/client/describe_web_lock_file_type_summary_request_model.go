// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebLockFileTypeSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeWebLockFileTypeSummaryRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeWebLockFileTypeSummaryRequest struct {
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeWebLockFileTypeSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebLockFileTypeSummaryRequest) GoString() string {
	return s.String()
}

func (s *DescribeWebLockFileTypeSummaryRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeWebLockFileTypeSummaryRequest) SetResourceDirectoryAccountId(v int64) *DescribeWebLockFileTypeSummaryRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeWebLockFileTypeSummaryRequest) Validate() error {
	return dara.Validate(s)
}

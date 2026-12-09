// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBackupRestoreCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeBackupRestoreCountRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeBackupRestoreCountRequest struct {
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeBackupRestoreCountRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupRestoreCountRequest) GoString() string {
	return s.String()
}

func (s *DescribeBackupRestoreCountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeBackupRestoreCountRequest) SetResourceDirectoryAccountId(v int64) *DescribeBackupRestoreCountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeBackupRestoreCountRequest) Validate() error {
	return dara.Validate(s)
}

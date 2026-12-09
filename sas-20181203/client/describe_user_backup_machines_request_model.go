// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUserBackupMachinesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeUserBackupMachinesRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeUserBackupMachinesRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeUserBackupMachinesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeUserBackupMachinesRequest) GoString() string {
	return s.String()
}

func (s *DescribeUserBackupMachinesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeUserBackupMachinesRequest) SetResourceDirectoryAccountId(v int64) *DescribeUserBackupMachinesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeUserBackupMachinesRequest) Validate() error {
	return dara.Validate(s)
}

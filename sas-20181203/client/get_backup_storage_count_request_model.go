// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBackupStorageCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetBackupStorageCountRequest
	GetResourceDirectoryAccountId() *int64
}

type GetBackupStorageCountRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetBackupStorageCountRequest) String() string {
	return dara.Prettify(s)
}

func (s GetBackupStorageCountRequest) GoString() string {
	return s.String()
}

func (s *GetBackupStorageCountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetBackupStorageCountRequest) SetResourceDirectoryAccountId(v int64) *GetBackupStorageCountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetBackupStorageCountRequest) Validate() error {
	return dara.Validate(s)
}

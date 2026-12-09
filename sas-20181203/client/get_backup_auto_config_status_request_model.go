// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBackupAutoConfigStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetBackupAutoConfigStatusRequest
	GetResourceDirectoryAccountId() *int64
}

type GetBackupAutoConfigStatusRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetBackupAutoConfigStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s GetBackupAutoConfigStatusRequest) GoString() string {
	return s.String()
}

func (s *GetBackupAutoConfigStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetBackupAutoConfigStatusRequest) SetResourceDirectoryAccountId(v int64) *GetBackupAutoConfigStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetBackupAutoConfigStatusRequest) Validate() error {
	return dara.Validate(s)
}

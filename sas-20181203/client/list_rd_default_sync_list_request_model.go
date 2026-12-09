// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRdDefaultSyncListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListRdDefaultSyncListRequest
	GetResourceDirectoryAccountId() *int64
}

type ListRdDefaultSyncListRequest struct {
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > To obtain this parameter, call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListRdDefaultSyncListRequest) String() string {
	return dara.Prettify(s)
}

func (s ListRdDefaultSyncListRequest) GoString() string {
	return s.String()
}

func (s *ListRdDefaultSyncListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListRdDefaultSyncListRequest) SetResourceDirectoryAccountId(v int64) *ListRdDefaultSyncListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListRdDefaultSyncListRequest) Validate() error {
	return dara.Validate(s)
}

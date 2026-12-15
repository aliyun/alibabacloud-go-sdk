// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAccountsInResourceDirectoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListAccountsInResourceDirectoryRequest
	GetResourceDirectoryAccountId() *int64
}

type ListAccountsInResourceDirectoryRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account ID.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListAccountsInResourceDirectoryRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAccountsInResourceDirectoryRequest) GoString() string {
	return s.String()
}

func (s *ListAccountsInResourceDirectoryRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListAccountsInResourceDirectoryRequest) SetResourceDirectoryAccountId(v int64) *ListAccountsInResourceDirectoryRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListAccountsInResourceDirectoryRequest) Validate() error {
	return dara.Validate(s)
}

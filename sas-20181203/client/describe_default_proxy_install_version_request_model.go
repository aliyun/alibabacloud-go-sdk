// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDefaultProxyInstallVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeDefaultProxyInstallVersionRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeDefaultProxyInstallVersionRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeDefaultProxyInstallVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDefaultProxyInstallVersionRequest) GoString() string {
	return s.String()
}

func (s *DescribeDefaultProxyInstallVersionRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeDefaultProxyInstallVersionRequest) SetResourceDirectoryAccountId(v int64) *DescribeDefaultProxyInstallVersionRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeDefaultProxyInstallVersionRequest) Validate() error {
	return dara.Validate(s)
}

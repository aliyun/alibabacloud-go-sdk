// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInstallCodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeInstallCodeRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeInstallCodeRequest struct {
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeInstallCodeRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeInstallCodeRequest) GoString() string {
	return s.String()
}

func (s *DescribeInstallCodeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeInstallCodeRequest) SetResourceDirectoryAccountId(v int64) *DescribeInstallCodeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeInstallCodeRequest) Validate() error {
	return dara.Validate(s)
}

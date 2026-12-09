// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeFixUsedCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeFixUsedCountRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeFixUsedCountRequest struct {
	// The ID of the member accounts (Alibaba Cloud accounts) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeFixUsedCountRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeFixUsedCountRequest) GoString() string {
	return s.String()
}

func (s *DescribeFixUsedCountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeFixUsedCountRequest) SetResourceDirectoryAccountId(v int64) *DescribeFixUsedCountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeFixUsedCountRequest) Validate() error {
	return dara.Validate(s)
}

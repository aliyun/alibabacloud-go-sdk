// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAllEntityRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeAllEntityRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeAllEntityRequest struct {
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeAllEntityRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAllEntityRequest) GoString() string {
	return s.String()
}

func (s *DescribeAllEntityRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeAllEntityRequest) SetResourceDirectoryAccountId(v int64) *DescribeAllEntityRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeAllEntityRequest) Validate() error {
	return dara.Validate(s)
}

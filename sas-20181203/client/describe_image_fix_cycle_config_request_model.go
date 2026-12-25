// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageFixCycleConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeImageFixCycleConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeImageFixCycleConfigRequest struct {
	// The ID of the member accounts in the resource directory (folder) (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeImageFixCycleConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageFixCycleConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageFixCycleConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageFixCycleConfigRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageFixCycleConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageFixCycleConfigRequest) Validate() error {
	return dara.Validate(s)
}

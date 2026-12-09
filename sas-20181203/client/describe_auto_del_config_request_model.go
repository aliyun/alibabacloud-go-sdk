// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAutoDelConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v string) *DescribeAutoDelConfigRequest
	GetResourceDirectoryAccountId() *string
}

type DescribeAutoDelConfigRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeAutoDelConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAutoDelConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribeAutoDelConfigRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeAutoDelConfigRequest) SetResourceDirectoryAccountId(v string) *DescribeAutoDelConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeAutoDelConfigRequest) Validate() error {
	return dara.Validate(s)
}

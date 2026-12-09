// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeModuleConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v string) *DescribeModuleConfigRequest
	GetResourceDirectoryAccountId() *string
}

type DescribeModuleConfigRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeModuleConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeModuleConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribeModuleConfigRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeModuleConfigRequest) SetResourceDirectoryAccountId(v string) *DescribeModuleConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeModuleConfigRequest) Validate() error {
	return dara.Validate(s)
}

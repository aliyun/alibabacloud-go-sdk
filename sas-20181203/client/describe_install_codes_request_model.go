// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInstallCodesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeInstallCodesRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeInstallCodesRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 1232428423234****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeInstallCodesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeInstallCodesRequest) GoString() string {
	return s.String()
}

func (s *DescribeInstallCodesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeInstallCodesRequest) SetResourceDirectoryAccountId(v int64) *DescribeInstallCodesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeInstallCodesRequest) Validate() error {
	return dara.Validate(s)
}

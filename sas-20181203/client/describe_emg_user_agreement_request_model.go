// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeEmgUserAgreementRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v string) *DescribeEmgUserAgreementRequest
	GetResourceDirectoryAccountId() *string
}

type DescribeEmgUserAgreementRequest struct {
	// The ID of the member accounts in the resource directory folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeEmgUserAgreementRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeEmgUserAgreementRequest) GoString() string {
	return s.String()
}

func (s *DescribeEmgUserAgreementRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeEmgUserAgreementRequest) SetResourceDirectoryAccountId(v string) *DescribeEmgUserAgreementRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeEmgUserAgreementRequest) Validate() error {
	return dara.Validate(s)
}

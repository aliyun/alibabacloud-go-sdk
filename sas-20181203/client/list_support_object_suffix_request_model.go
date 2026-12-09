// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSupportObjectSuffixRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListSupportObjectSuffixRequest
	GetResourceDirectoryAccountId() *int64
}

type ListSupportObjectSuffixRequest struct {
	// The ID of the member accounts in the resource folder. Member accounts are Alibaba Cloud accounts. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListSupportObjectSuffixRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSupportObjectSuffixRequest) GoString() string {
	return s.String()
}

func (s *ListSupportObjectSuffixRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListSupportObjectSuffixRequest) SetResourceDirectoryAccountId(v int64) *ListSupportObjectSuffixRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListSupportObjectSuffixRequest) Validate() error {
	return dara.Validate(s)
}

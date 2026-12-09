// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSystemClientRuleTypesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListSystemClientRuleTypesRequest
	GetResourceDirectoryAccountId() *int64
}

type ListSystemClientRuleTypesRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListSystemClientRuleTypesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSystemClientRuleTypesRequest) GoString() string {
	return s.String()
}

func (s *ListSystemClientRuleTypesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListSystemClientRuleTypesRequest) SetResourceDirectoryAccountId(v int64) *ListSystemClientRuleTypesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListSystemClientRuleTypesRequest) Validate() error {
	return dara.Validate(s)
}

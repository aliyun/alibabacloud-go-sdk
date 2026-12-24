// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListClientUserDefineRuleTypesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListClientUserDefineRuleTypesRequest
	GetResourceDirectoryAccountId() *int64
}

type ListClientUserDefineRuleTypesRequest struct {
	// The ID of the primary Alibaba Cloud account of the member accounts in the resource folder.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListClientUserDefineRuleTypesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListClientUserDefineRuleTypesRequest) GoString() string {
	return s.String()
}

func (s *ListClientUserDefineRuleTypesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListClientUserDefineRuleTypesRequest) SetResourceDirectoryAccountId(v int64) *ListClientUserDefineRuleTypesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListClientUserDefineRuleTypesRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListContainerDefenseRuleClustersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListContainerDefenseRuleClustersRequest
	GetResourceDirectoryAccountId() *int64
}

type ListContainerDefenseRuleClustersRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListContainerDefenseRuleClustersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListContainerDefenseRuleClustersRequest) GoString() string {
	return s.String()
}

func (s *ListContainerDefenseRuleClustersRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListContainerDefenseRuleClustersRequest) SetResourceDirectoryAccountId(v int64) *ListContainerDefenseRuleClustersRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListContainerDefenseRuleClustersRequest) Validate() error {
	return dara.Validate(s)
}

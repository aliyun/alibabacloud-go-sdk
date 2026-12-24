// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteInterceptionRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *DeleteInterceptionRuleRequest
	GetClusterId() *string
	SetResourceDirectoryAccountId(v int64) *DeleteInterceptionRuleRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleIds(v []*int64) *DeleteInterceptionRuleRequest
	GetRuleIds() []*int64
}

type DeleteInterceptionRuleRequest struct {
	// The ID of the cluster to query.
	//
	// > You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// cdf629147cc3747d292a3f587xxxxxxxx
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The IDs of the rules to delete.
	RuleIds []*int64 `json:"RuleIds,omitempty" xml:"RuleIds,omitempty" type:"Repeated"`
}

func (s DeleteInterceptionRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteInterceptionRuleRequest) GoString() string {
	return s.String()
}

func (s *DeleteInterceptionRuleRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *DeleteInterceptionRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteInterceptionRuleRequest) GetRuleIds() []*int64 {
	return s.RuleIds
}

func (s *DeleteInterceptionRuleRequest) SetClusterId(v string) *DeleteInterceptionRuleRequest {
	s.ClusterId = &v
	return s
}

func (s *DeleteInterceptionRuleRequest) SetResourceDirectoryAccountId(v int64) *DeleteInterceptionRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteInterceptionRuleRequest) SetRuleIds(v []*int64) *DeleteInterceptionRuleRequest {
	s.RuleIds = v
	return s
}

func (s *DeleteInterceptionRuleRequest) Validate() error {
	return dara.Validate(s)
}

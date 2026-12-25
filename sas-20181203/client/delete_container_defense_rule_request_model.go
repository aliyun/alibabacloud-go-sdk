// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteContainerDefenseRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DeleteContainerDefenseRuleRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleIds(v []*int64) *DeleteContainerDefenseRuleRequest
	GetRuleIds() []*int64
}

type DeleteContainerDefenseRuleRequest struct {
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The IDs of the rules to delete.
	//
	// > You can call the [ListContainerDefenseRule](https://help.aliyun.com/document_detail/2590599.html) operation to obtain this parameter.
	RuleIds []*int64 `json:"RuleIds,omitempty" xml:"RuleIds,omitempty" type:"Repeated"`
}

func (s DeleteContainerDefenseRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteContainerDefenseRuleRequest) GoString() string {
	return s.String()
}

func (s *DeleteContainerDefenseRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteContainerDefenseRuleRequest) GetRuleIds() []*int64 {
	return s.RuleIds
}

func (s *DeleteContainerDefenseRuleRequest) SetResourceDirectoryAccountId(v int64) *DeleteContainerDefenseRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteContainerDefenseRuleRequest) SetRuleIds(v []*int64) *DeleteContainerDefenseRuleRequest {
	s.RuleIds = v
	return s
}

func (s *DeleteContainerDefenseRuleRequest) Validate() error {
	return dara.Validate(s)
}

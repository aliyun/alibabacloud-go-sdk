// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSasContainerWebDefenseRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DeleteSasContainerWebDefenseRuleRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleId(v int64) *DeleteSasContainerWebDefenseRuleRequest
	GetRuleId() *int64
}

type DeleteSasContainerWebDefenseRuleRequest struct {
	// The ID of the member account in the resource folder (Alibaba Cloud account).
	//
	// >Call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The rule ID.
	//
	// > You can call the ListContainerWebDefenseRule operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 400597
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
}

func (s DeleteSasContainerWebDefenseRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSasContainerWebDefenseRuleRequest) GoString() string {
	return s.String()
}

func (s *DeleteSasContainerWebDefenseRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteSasContainerWebDefenseRuleRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *DeleteSasContainerWebDefenseRuleRequest) SetResourceDirectoryAccountId(v int64) *DeleteSasContainerWebDefenseRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteSasContainerWebDefenseRuleRequest) SetRuleId(v int64) *DeleteSasContainerWebDefenseRuleRequest {
	s.RuleId = &v
	return s
}

func (s *DeleteSasContainerWebDefenseRuleRequest) Validate() error {
	return dara.Validate(s)
}

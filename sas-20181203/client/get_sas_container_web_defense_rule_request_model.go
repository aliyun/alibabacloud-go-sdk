// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSasContainerWebDefenseRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetSasContainerWebDefenseRuleRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleId(v int64) *GetSasContainerWebDefenseRuleRequest
	GetRuleId() *int64
}

type GetSasContainerWebDefenseRuleRequest struct {
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The rule ID.
	//
	// > You can call the [ListSasContainerWebDefenseRule](~~ListSasContainerWebDefenseRule~~) operation to obtain this parameter.
	//
	// This parameter is required. If it is not provided, the API returns HTTP 400 with the error code -101.
	//
	// example:
	//
	// 1600009
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
}

func (s GetSasContainerWebDefenseRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSasContainerWebDefenseRuleRequest) GoString() string {
	return s.String()
}

func (s *GetSasContainerWebDefenseRuleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetSasContainerWebDefenseRuleRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *GetSasContainerWebDefenseRuleRequest) SetResourceDirectoryAccountId(v int64) *GetSasContainerWebDefenseRuleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetSasContainerWebDefenseRuleRequest) SetRuleId(v int64) *GetSasContainerWebDefenseRuleRequest {
	s.RuleId = &v
	return s
}

func (s *GetSasContainerWebDefenseRuleRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSasContainerWebDefenseRuleApplicationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetSasContainerWebDefenseRuleApplicationRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleId(v int64) *GetSasContainerWebDefenseRuleApplicationRequest
	GetRuleId() *int64
}

type GetSasContainerWebDefenseRuleApplicationRequest struct {
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The rule ID.
	//
	// > You can call the [ListSasContainerWebDefenseRule](~~ListSasContainerWebDefenseRule~~) operation to obtain this parameter.
	//
	// This parameter is required. If it is not provided, the API returns HTTP 400 with the error code -101.
	//
	// example:
	//
	// 400599
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
}

func (s GetSasContainerWebDefenseRuleApplicationRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSasContainerWebDefenseRuleApplicationRequest) GoString() string {
	return s.String()
}

func (s *GetSasContainerWebDefenseRuleApplicationRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetSasContainerWebDefenseRuleApplicationRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *GetSasContainerWebDefenseRuleApplicationRequest) SetResourceDirectoryAccountId(v int64) *GetSasContainerWebDefenseRuleApplicationRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetSasContainerWebDefenseRuleApplicationRequest) SetRuleId(v int64) *GetSasContainerWebDefenseRuleApplicationRequest {
	s.RuleId = &v
	return s
}

func (s *GetSasContainerWebDefenseRuleApplicationRequest) Validate() error {
	return dara.Validate(s)
}

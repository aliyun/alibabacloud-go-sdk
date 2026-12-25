// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSasContainerWebDefenseRuleCriteriaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetSasContainerWebDefenseRuleCriteriaRequest
	GetResourceDirectoryAccountId() *int64
	SetValue(v string) *GetSasContainerWebDefenseRuleCriteriaRequest
	GetValue() *string
}

type GetSasContainerWebDefenseRuleCriteriaRequest struct {
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies the value of the query condition. Fuzzy matching is supported.
	//
	// example:
	//
	// 525
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s GetSasContainerWebDefenseRuleCriteriaRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSasContainerWebDefenseRuleCriteriaRequest) GoString() string {
	return s.String()
}

func (s *GetSasContainerWebDefenseRuleCriteriaRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetSasContainerWebDefenseRuleCriteriaRequest) GetValue() *string {
	return s.Value
}

func (s *GetSasContainerWebDefenseRuleCriteriaRequest) SetResourceDirectoryAccountId(v int64) *GetSasContainerWebDefenseRuleCriteriaRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetSasContainerWebDefenseRuleCriteriaRequest) SetValue(v string) *GetSasContainerWebDefenseRuleCriteriaRequest {
	s.Value = &v
	return s
}

func (s *GetSasContainerWebDefenseRuleCriteriaRequest) Validate() error {
	return dara.Validate(s)
}

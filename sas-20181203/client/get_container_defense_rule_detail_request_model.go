// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetContainerDefenseRuleDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *GetContainerDefenseRuleDetailRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetContainerDefenseRuleDetailRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleId(v int64) *GetContainerDefenseRuleDetailRequest
	GetRuleId() *int64
}

type GetContainerDefenseRuleDetailRequest struct {
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang                       *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The rule ID.
	//
	// > You can call the [ListContainerDefenseRule](https://help.aliyun.com/document_detail/2590599.html) operation to obtain this parameter.
	//
	// This parameter is required. If it is not provided, the API returns HTTP 400 and the error code -101.
	//
	// example:
	//
	// 156
	RuleId *int64 `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
}

func (s GetContainerDefenseRuleDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetContainerDefenseRuleDetailRequest) GoString() string {
	return s.String()
}

func (s *GetContainerDefenseRuleDetailRequest) GetLang() *string {
	return s.Lang
}

func (s *GetContainerDefenseRuleDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetContainerDefenseRuleDetailRequest) GetRuleId() *int64 {
	return s.RuleId
}

func (s *GetContainerDefenseRuleDetailRequest) SetLang(v string) *GetContainerDefenseRuleDetailRequest {
	s.Lang = &v
	return s
}

func (s *GetContainerDefenseRuleDetailRequest) SetResourceDirectoryAccountId(v int64) *GetContainerDefenseRuleDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetContainerDefenseRuleDetailRequest) SetRuleId(v int64) *GetContainerDefenseRuleDetailRequest {
	s.RuleId = &v
	return s
}

func (s *GetContainerDefenseRuleDetailRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSystemRuleAggregationTypesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *ListSystemRuleAggregationTypesRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *ListSystemRuleAggregationTypesRequest
	GetResourceDirectoryAccountId() *int64
}

type ListSystemRuleAggregationTypesRequest struct {
	// The language of the request and response. Default value: zh. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListSystemRuleAggregationTypesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSystemRuleAggregationTypesRequest) GoString() string {
	return s.String()
}

func (s *ListSystemRuleAggregationTypesRequest) GetLang() *string {
	return s.Lang
}

func (s *ListSystemRuleAggregationTypesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListSystemRuleAggregationTypesRequest) SetLang(v string) *ListSystemRuleAggregationTypesRequest {
	s.Lang = &v
	return s
}

func (s *ListSystemRuleAggregationTypesRequest) SetResourceDirectoryAccountId(v int64) *ListSystemRuleAggregationTypesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListSystemRuleAggregationTypesRequest) Validate() error {
	return dara.Validate(s)
}

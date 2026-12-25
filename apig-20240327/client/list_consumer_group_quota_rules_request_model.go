// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListConsumerGroupQuotaRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *ListConsumerGroupQuotaRulesRequest
	GetGatewayId() *string
	SetKeyword(v string) *ListConsumerGroupQuotaRulesRequest
	GetKeyword() *string
	SetPageNumber(v int32) *ListConsumerGroupQuotaRulesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListConsumerGroupQuotaRulesRequest
	GetPageSize() *int32
	SetRuleStatus(v string) *ListConsumerGroupQuotaRulesRequest
	GetRuleStatus() *string
}

type ListConsumerGroupQuotaRulesRequest struct {
	// The ID of the gateway. This parameter is optional. If specified, the results are filtered by the exact gateway ID.
	//
	// example:
	//
	// gw-123456
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The keyword for the rule name. This parameter is optional. If specified, the results are filtered by fuzzy match on the rule name.
	//
	// example:
	//
	// daily
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. Default value: 10. Valid values: 1 to 500.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The status of the rule. This parameter is optional. Valid values: enabled and disabled. If not specified, all statuses are queried.
	//
	// example:
	//
	// enabled
	RuleStatus *string `json:"ruleStatus,omitempty" xml:"ruleStatus,omitempty"`
}

func (s ListConsumerGroupQuotaRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListConsumerGroupQuotaRulesRequest) GoString() string {
	return s.String()
}

func (s *ListConsumerGroupQuotaRulesRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ListConsumerGroupQuotaRulesRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListConsumerGroupQuotaRulesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListConsumerGroupQuotaRulesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListConsumerGroupQuotaRulesRequest) GetRuleStatus() *string {
	return s.RuleStatus
}

func (s *ListConsumerGroupQuotaRulesRequest) SetGatewayId(v string) *ListConsumerGroupQuotaRulesRequest {
	s.GatewayId = &v
	return s
}

func (s *ListConsumerGroupQuotaRulesRequest) SetKeyword(v string) *ListConsumerGroupQuotaRulesRequest {
	s.Keyword = &v
	return s
}

func (s *ListConsumerGroupQuotaRulesRequest) SetPageNumber(v int32) *ListConsumerGroupQuotaRulesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListConsumerGroupQuotaRulesRequest) SetPageSize(v int32) *ListConsumerGroupQuotaRulesRequest {
	s.PageSize = &v
	return s
}

func (s *ListConsumerGroupQuotaRulesRequest) SetRuleStatus(v string) *ListConsumerGroupQuotaRulesRequest {
	s.RuleStatus = &v
	return s
}

func (s *ListConsumerGroupQuotaRulesRequest) Validate() error {
	return dara.Validate(s)
}

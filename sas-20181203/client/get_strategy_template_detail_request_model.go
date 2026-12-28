// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStrategyTemplateDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetStrategyTemplateDetailRequest
	GetResourceDirectoryAccountId() *int64
	SetStrategyId(v int64) *GetStrategyTemplateDetailRequest
	GetStrategyId() *int64
}

type GetStrategyTemplateDetailRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the rule template.
	//
	// >You can call the [GetOpaStrategyTemplateSummary](~~GetOpaStrategyTemplateSummary~~) operation to obtain this parameter.
	//
	// example:
	//
	// 2
	StrategyId *int64 `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s GetStrategyTemplateDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetStrategyTemplateDetailRequest) GoString() string {
	return s.String()
}

func (s *GetStrategyTemplateDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetStrategyTemplateDetailRequest) GetStrategyId() *int64 {
	return s.StrategyId
}

func (s *GetStrategyTemplateDetailRequest) SetResourceDirectoryAccountId(v int64) *GetStrategyTemplateDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetStrategyTemplateDetailRequest) SetStrategyId(v int64) *GetStrategyTemplateDetailRequest {
	s.StrategyId = &v
	return s
}

func (s *GetStrategyTemplateDetailRequest) Validate() error {
	return dara.Validate(s)
}

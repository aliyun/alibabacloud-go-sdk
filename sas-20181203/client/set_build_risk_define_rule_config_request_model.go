// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetBuildRiskDefineRuleConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfig(v string) *SetBuildRiskDefineRuleConfigRequest
	GetConfig() *string
	SetResourceDirectoryAccountId(v int64) *SetBuildRiskDefineRuleConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type SetBuildRiskDefineRuleConfigRequest struct {
	// The risk items for the risk scan configuration of image build instructions. Valid values:
	//
	// - **classKey**: the value of the ClassKey field in RuleTree
	//
	// - **ruleList**: the value of the RuleKey field in RuleList
	//
	// > Call the [GetBuildRiskDefineRuleConfig](~~GetBuildRiskDefineRuleConfig~~) operation to obtain this parameter.
	//
	// example:
	//
	// [
	//
	// 	{
	//
	// 		"classKey": "other",
	//
	// 		"ruleList": [
	//
	// 			"add",
	//
	// 			"apk"
	//
	// 		]
	//
	// 	}
	//
	// ]
	Config *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s SetBuildRiskDefineRuleConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s SetBuildRiskDefineRuleConfigRequest) GoString() string {
	return s.String()
}

func (s *SetBuildRiskDefineRuleConfigRequest) GetConfig() *string {
	return s.Config
}

func (s *SetBuildRiskDefineRuleConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *SetBuildRiskDefineRuleConfigRequest) SetConfig(v string) *SetBuildRiskDefineRuleConfigRequest {
	s.Config = &v
	return s
}

func (s *SetBuildRiskDefineRuleConfigRequest) SetResourceDirectoryAccountId(v int64) *SetBuildRiskDefineRuleConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *SetBuildRiskDefineRuleConfigRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBuildRiskDefineRuleConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *GetBuildRiskDefineRuleConfigRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetBuildRiskDefineRuleConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type GetBuildRiskDefineRuleConfigRequest struct {
	// The language type of the request and response messages. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetBuildRiskDefineRuleConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s GetBuildRiskDefineRuleConfigRequest) GoString() string {
	return s.String()
}

func (s *GetBuildRiskDefineRuleConfigRequest) GetLang() *string {
	return s.Lang
}

func (s *GetBuildRiskDefineRuleConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetBuildRiskDefineRuleConfigRequest) SetLang(v string) *GetBuildRiskDefineRuleConfigRequest {
	s.Lang = &v
	return s
}

func (s *GetBuildRiskDefineRuleConfigRequest) SetResourceDirectoryAccountId(v int64) *GetBuildRiskDefineRuleConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetBuildRiskDefineRuleConfigRequest) Validate() error {
	return dara.Validate(s)
}

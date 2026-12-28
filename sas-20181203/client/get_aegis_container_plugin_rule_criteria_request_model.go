// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAegisContainerPluginRuleCriteriaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *GetAegisContainerPluginRuleCriteriaRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetAegisContainerPluginRuleCriteriaRequest
	GetResourceDirectoryAccountId() *int64
	SetValue(v string) *GetAegisContainerPluginRuleCriteriaRequest
	GetValue() *string
}

type GetAegisContainerPluginRuleCriteriaRequest struct {
	// The language of the request and response messages. Valid values:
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
	// The value of the matching condition for the plug-in.
	//
	// example:
	//
	// ss
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s GetAegisContainerPluginRuleCriteriaRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAegisContainerPluginRuleCriteriaRequest) GoString() string {
	return s.String()
}

func (s *GetAegisContainerPluginRuleCriteriaRequest) GetLang() *string {
	return s.Lang
}

func (s *GetAegisContainerPluginRuleCriteriaRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAegisContainerPluginRuleCriteriaRequest) GetValue() *string {
	return s.Value
}

func (s *GetAegisContainerPluginRuleCriteriaRequest) SetLang(v string) *GetAegisContainerPluginRuleCriteriaRequest {
	s.Lang = &v
	return s
}

func (s *GetAegisContainerPluginRuleCriteriaRequest) SetResourceDirectoryAccountId(v int64) *GetAegisContainerPluginRuleCriteriaRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAegisContainerPluginRuleCriteriaRequest) SetValue(v string) *GetAegisContainerPluginRuleCriteriaRequest {
	s.Value = &v
	return s
}

func (s *GetAegisContainerPluginRuleCriteriaRequest) Validate() error {
	return dara.Validate(s)
}

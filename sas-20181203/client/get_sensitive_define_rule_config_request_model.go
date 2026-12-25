// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSensitiveDefineRuleConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *GetSensitiveDefineRuleConfigRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetSensitiveDefineRuleConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetSource(v string) *GetSensitiveDefineRuleConfigRequest
	GetSource() *string
}

type GetSensitiveDefineRuleConfigRequest struct {
	// Specifies the language for the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang                       *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source of the sensitive file check items. Valid values:
	//
	// - **image**: Image.
	//
	// - **agentless**: Agentless.
	//
	// This parameter is optional. If this parameter is omitted or set to a value other than **agentless**, the system processes the request based on the image source (default) and returns only the check item configurations for the image source, not all sources.
	//
	// example:
	//
	// image
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
}

func (s GetSensitiveDefineRuleConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSensitiveDefineRuleConfigRequest) GoString() string {
	return s.String()
}

func (s *GetSensitiveDefineRuleConfigRequest) GetLang() *string {
	return s.Lang
}

func (s *GetSensitiveDefineRuleConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetSensitiveDefineRuleConfigRequest) GetSource() *string {
	return s.Source
}

func (s *GetSensitiveDefineRuleConfigRequest) SetLang(v string) *GetSensitiveDefineRuleConfigRequest {
	s.Lang = &v
	return s
}

func (s *GetSensitiveDefineRuleConfigRequest) SetResourceDirectoryAccountId(v int64) *GetSensitiveDefineRuleConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetSensitiveDefineRuleConfigRequest) SetSource(v string) *GetSensitiveDefineRuleConfigRequest {
	s.Source = &v
	return s
}

func (s *GetSensitiveDefineRuleConfigRequest) Validate() error {
	return dara.Validate(s)
}

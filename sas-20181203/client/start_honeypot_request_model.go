// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartHoneypotRequest interface {
	dara.Model
	String() string
	GoString() string
	SetHoneypotId(v string) *StartHoneypotRequest
	GetHoneypotId() *string
	SetLang(v string) *StartHoneypotRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *StartHoneypotRequest
	GetResourceDirectoryAccountId() *int64
}

type StartHoneypotRequest struct {
	// The honeypot ID.
	//
	// > You can call the [ListHoneypot](~~ListHoneypot~~) operation to retrieve the value.
	//
	// This parameter is required.
	//
	// example:
	//
	// dba7d44775be8e0e5888ee3b1a62554a93d2512247cabc38ddeac17a3b3f****
	HoneypotId *string `json:"HoneypotId,omitempty" xml:"HoneypotId,omitempty"`
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s StartHoneypotRequest) String() string {
	return dara.Prettify(s)
}

func (s StartHoneypotRequest) GoString() string {
	return s.String()
}

func (s *StartHoneypotRequest) GetHoneypotId() *string {
	return s.HoneypotId
}

func (s *StartHoneypotRequest) GetLang() *string {
	return s.Lang
}

func (s *StartHoneypotRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *StartHoneypotRequest) SetHoneypotId(v string) *StartHoneypotRequest {
	s.HoneypotId = &v
	return s
}

func (s *StartHoneypotRequest) SetLang(v string) *StartHoneypotRequest {
	s.Lang = &v
	return s
}

func (s *StartHoneypotRequest) SetResourceDirectoryAccountId(v int64) *StartHoneypotRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *StartHoneypotRequest) Validate() error {
	return dara.Validate(s)
}

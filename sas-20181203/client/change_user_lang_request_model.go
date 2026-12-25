// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChangeUserLangRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ChangeUserLangRequest
	GetResourceDirectoryAccountId() *int64
	SetUserLang(v string) *ChangeUserLangRequest
	GetUserLang() *string
}

type ChangeUserLangRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Sets the language. Valid values:
	//
	// - zh: Chinese
	//
	// - en: English
	//
	// example:
	//
	// zh
	UserLang *string `json:"UserLang,omitempty" xml:"UserLang,omitempty"`
}

func (s ChangeUserLangRequest) String() string {
	return dara.Prettify(s)
}

func (s ChangeUserLangRequest) GoString() string {
	return s.String()
}

func (s *ChangeUserLangRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ChangeUserLangRequest) GetUserLang() *string {
	return s.UserLang
}

func (s *ChangeUserLangRequest) SetResourceDirectoryAccountId(v int64) *ChangeUserLangRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ChangeUserLangRequest) SetUserLang(v string) *ChangeUserLangRequest {
	s.UserLang = &v
	return s
}

func (s *ChangeUserLangRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPrivateRegistryTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *ListPrivateRegistryTypeRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *ListPrivateRegistryTypeRequest
	GetResourceDirectoryAccountId() *int64
}

type ListPrivateRegistryTypeRequest struct {
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListPrivateRegistryTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPrivateRegistryTypeRequest) GoString() string {
	return s.String()
}

func (s *ListPrivateRegistryTypeRequest) GetLang() *string {
	return s.Lang
}

func (s *ListPrivateRegistryTypeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListPrivateRegistryTypeRequest) SetLang(v string) *ListPrivateRegistryTypeRequest {
	s.Lang = &v
	return s
}

func (s *ListPrivateRegistryTypeRequest) SetResourceDirectoryAccountId(v int64) *ListPrivateRegistryTypeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListPrivateRegistryTypeRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckUserHasEcsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *CheckUserHasEcsRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *CheckUserHasEcsRequest
	GetResourceDirectoryAccountId() *int64
}

type CheckUserHasEcsRequest struct {
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource directory (folder). The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s CheckUserHasEcsRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckUserHasEcsRequest) GoString() string {
	return s.String()
}

func (s *CheckUserHasEcsRequest) GetLang() *string {
	return s.Lang
}

func (s *CheckUserHasEcsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CheckUserHasEcsRequest) SetLang(v string) *CheckUserHasEcsRequest {
	s.Lang = &v
	return s
}

func (s *CheckUserHasEcsRequest) SetResourceDirectoryAccountId(v int64) *CheckUserHasEcsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CheckUserHasEcsRequest) Validate() error {
	return dara.Validate(s)
}

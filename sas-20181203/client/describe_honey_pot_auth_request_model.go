// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeHoneyPotAuthRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeHoneyPotAuthRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeHoneyPotAuthRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeHoneyPotAuthRequest struct {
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
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeHoneyPotAuthRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeHoneyPotAuthRequest) GoString() string {
	return s.String()
}

func (s *DescribeHoneyPotAuthRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeHoneyPotAuthRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeHoneyPotAuthRequest) SetLang(v string) *DescribeHoneyPotAuthRequest {
	s.Lang = &v
	return s
}

func (s *DescribeHoneyPotAuthRequest) SetResourceDirectoryAccountId(v int64) *DescribeHoneyPotAuthRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeHoneyPotAuthRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMatchedMaliciousNamesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeMatchedMaliciousNamesRequest
	GetLang() *string
	SetLevels(v string) *DescribeMatchedMaliciousNamesRequest
	GetLevels() *string
	SetResourceDirectoryAccountId(v int64) *DescribeMatchedMaliciousNamesRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeMatchedMaliciousNamesRequest struct {
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The severity levels of the malicious image samples to query. You can specify multiple values separated by commas (,). Valid values:
	//
	// - **serious**: Urgent.
	//
	// - **suspicious**: Suspicious.
	//
	// - **remind**: Reminder.
	//
	// example:
	//
	// serious
	Levels *string `json:"Levels,omitempty" xml:"Levels,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeMatchedMaliciousNamesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeMatchedMaliciousNamesRequest) GoString() string {
	return s.String()
}

func (s *DescribeMatchedMaliciousNamesRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeMatchedMaliciousNamesRequest) GetLevels() *string {
	return s.Levels
}

func (s *DescribeMatchedMaliciousNamesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeMatchedMaliciousNamesRequest) SetLang(v string) *DescribeMatchedMaliciousNamesRequest {
	s.Lang = &v
	return s
}

func (s *DescribeMatchedMaliciousNamesRequest) SetLevels(v string) *DescribeMatchedMaliciousNamesRequest {
	s.Levels = &v
	return s
}

func (s *DescribeMatchedMaliciousNamesRequest) SetResourceDirectoryAccountId(v int64) *DescribeMatchedMaliciousNamesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeMatchedMaliciousNamesRequest) Validate() error {
	return dara.Validate(s)
}

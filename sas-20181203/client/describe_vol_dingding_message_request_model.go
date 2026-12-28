// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVolDingdingMessageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeVolDingdingMessageRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeVolDingdingMessageRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeVolDingdingMessageRequest
	GetSourceIp() *string
}

type DescribeVolDingdingMessageRequest struct {
	// Specifies the language type for requests and received messages. Default value: **zh**. Valid values:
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
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 1.2.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeVolDingdingMessageRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVolDingdingMessageRequest) GoString() string {
	return s.String()
}

func (s *DescribeVolDingdingMessageRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeVolDingdingMessageRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeVolDingdingMessageRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeVolDingdingMessageRequest) SetLang(v string) *DescribeVolDingdingMessageRequest {
	s.Lang = &v
	return s
}

func (s *DescribeVolDingdingMessageRequest) SetResourceDirectoryAccountId(v int64) *DescribeVolDingdingMessageRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeVolDingdingMessageRequest) SetSourceIp(v string) *DescribeVolDingdingMessageRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeVolDingdingMessageRequest) Validate() error {
	return dara.Validate(s)
}

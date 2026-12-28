// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeNotificationTargetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddress(v string) *DescribeNotificationTargetsRequest
	GetAddress() *string
	SetChannelType(v string) *DescribeNotificationTargetsRequest
	GetChannelType() *string
	SetMaxResults(v int32) *DescribeNotificationTargetsRequest
	GetMaxResults() *int32
	SetName(v string) *DescribeNotificationTargetsRequest
	GetName() *string
}

type DescribeNotificationTargetsRequest struct {
	// The channel address used to filter notification targets. When an address is provided, `channelType` must also be specified. Email channels use email addresses, SMS and call channels use phone numbers, and webhook channels use webhook URLs.
	//
	// example:
	//
	// ops@example.com
	Address *string `json:"address,omitempty" xml:"address,omitempty"`
	// The channel type used to filter notification targets. If not specified, both contacts and webhooks are queried. Valid values: `EMAIL` (email), `SMS` (text message), `CALL` (phone call), `WEBHOOK` (custom webhook), `DINGTALK` (DingTalk chatbot), `FEISHU` (Lark chatbot), `WECHAT` (WeCom chatbot), and `SLACK` (Slack).
	//
	// example:
	//
	// EMAIL
	ChannelType *string `json:"channelType,omitempty" xml:"channelType,omitempty"`
	// The maximum number of notification targets to return. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The name used for fuzzy matching of notification targets. If both `name` and `address` are specified, the results must meet both filter conditions.
	//
	// example:
	//
	// Operations
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s DescribeNotificationTargetsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeNotificationTargetsRequest) GoString() string {
	return s.String()
}

func (s *DescribeNotificationTargetsRequest) GetAddress() *string {
	return s.Address
}

func (s *DescribeNotificationTargetsRequest) GetChannelType() *string {
	return s.ChannelType
}

func (s *DescribeNotificationTargetsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeNotificationTargetsRequest) GetName() *string {
	return s.Name
}

func (s *DescribeNotificationTargetsRequest) SetAddress(v string) *DescribeNotificationTargetsRequest {
	s.Address = &v
	return s
}

func (s *DescribeNotificationTargetsRequest) SetChannelType(v string) *DescribeNotificationTargetsRequest {
	s.ChannelType = &v
	return s
}

func (s *DescribeNotificationTargetsRequest) SetMaxResults(v int32) *DescribeNotificationTargetsRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeNotificationTargetsRequest) SetName(v string) *DescribeNotificationTargetsRequest {
	s.Name = &v
	return s
}

func (s *DescribeNotificationTargetsRequest) Validate() error {
	return dara.Validate(s)
}

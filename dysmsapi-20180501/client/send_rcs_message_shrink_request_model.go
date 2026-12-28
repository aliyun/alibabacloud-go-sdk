// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendRcsMessageShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentId(v string) *SendRcsMessageShrinkRequest
	GetAgentId() *string
	SetContentShrink(v string) *SendRcsMessageShrinkRequest
	GetContentShrink() *string
	SetExtra(v string) *SendRcsMessageShrinkRequest
	GetExtra() *string
	SetRecipient(v string) *SendRcsMessageShrinkRequest
	GetRecipient() *string
}

type SendRcsMessageShrinkRequest struct {
	// The RCS agent ID used to send the message. Specify the platform agent ID under the current account. The ID must be exactly 20 Unicode code points in length and cannot consist entirely of whitespace characters. Do not specify the ID assigned by the supplier.
	//
	// example:
	//
	// RCSAGENT000000000001
	AgentId *string `json:"AgentId,omitempty" xml:"AgentId,omitempty"`
	// The message content. You must specify the Type parameter and the corresponding content. If you use an SDK, pass the content object. If you construct an RPC request, serialize the content into a UTF-8 JSON string and encode it once according to the signature rules. The maximum size of the content after platform conversion is 250,000 bytes, which includes buttons, links, and escape characters, but excludes the media files themselves and the Extra parameter.
	ContentShrink *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The custom business string, such as an order ID or transaction ID, up to 256 Unicode code points. The downstream status receipt returns this value as-is in the root-level extra field. Do not use it to deduplicate send requests.
	//
	// example:
	//
	// APPT-001
	Extra *string `json:"Extra,omitempty" xml:"Extra,omitempty"`
	// The international mobile phone number of the recipient. Specify the country or region code and the mobile phone number. The number must contain 2 to 15 digits, cannot start with 0, and can be prefixed with a plus sign (+). Do not include spaces, hyphens, parentheses, or the 00 prefix. Mobile phone numbers in the Chinese mainland (+86) are not supported.
	//
	// example:
	//
	// +12025550123
	Recipient *string `json:"Recipient,omitempty" xml:"Recipient,omitempty"`
}

func (s SendRcsMessageShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageShrinkRequest) GoString() string {
	return s.String()
}

func (s *SendRcsMessageShrinkRequest) GetAgentId() *string {
	return s.AgentId
}

func (s *SendRcsMessageShrinkRequest) GetContentShrink() *string {
	return s.ContentShrink
}

func (s *SendRcsMessageShrinkRequest) GetExtra() *string {
	return s.Extra
}

func (s *SendRcsMessageShrinkRequest) GetRecipient() *string {
	return s.Recipient
}

func (s *SendRcsMessageShrinkRequest) SetAgentId(v string) *SendRcsMessageShrinkRequest {
	s.AgentId = &v
	return s
}

func (s *SendRcsMessageShrinkRequest) SetContentShrink(v string) *SendRcsMessageShrinkRequest {
	s.ContentShrink = &v
	return s
}

func (s *SendRcsMessageShrinkRequest) SetExtra(v string) *SendRcsMessageShrinkRequest {
	s.Extra = &v
	return s
}

func (s *SendRcsMessageShrinkRequest) SetRecipient(v string) *SendRcsMessageShrinkRequest {
	s.Recipient = &v
	return s
}

func (s *SendRcsMessageShrinkRequest) Validate() error {
	return dara.Validate(s)
}

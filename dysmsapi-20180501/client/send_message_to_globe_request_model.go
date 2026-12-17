// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendMessageToGlobeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChannelId(v string) *SendMessageToGlobeRequest
	GetChannelId() *string
	SetFrom(v string) *SendMessageToGlobeRequest
	GetFrom() *string
	SetMessage(v string) *SendMessageToGlobeRequest
	GetMessage() *string
	SetTaskId(v string) *SendMessageToGlobeRequest
	GetTaskId() *string
	SetTo(v string) *SendMessageToGlobeRequest
	GetTo() *string
	SetType(v string) *SendMessageToGlobeRequest
	GetType() *string
	SetValidityPeriod(v int64) *SendMessageToGlobeRequest
	GetValidityPeriod() *int64
}

type SendMessageToGlobeRequest struct {
	// The channel ID.
	//
	// example:
	//
	// 3790
	ChannelId *string `json:"ChannelId,omitempty" xml:"ChannelId,omitempty"`
	// The sender ID. Sender IDs are supported and can contain only digits and letters. A sender ID that contains letters can be up to 11 characters in length, and a sender ID that contains only digits can be up to 15 characters in length.
	//
	// example:
	//
	// Alicloud321
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// The content of the text message.
	//
	// This parameter is required.
	//
	// example:
	//
	// Hello
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The task ID. The ID can be up to 255 characters in length. You can obtain the task ID from the TaskId field in the text message receipt.
	//
	// example:
	//
	// 123****789
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The recipient phone number. Format: `Country code+Phone number`. Example: 8521245567\*\*\*\*.
	//
	// For more information about country codes, see [Dialing codes](https://www.alibabacloud.com/help/zh/short-message-service/latest/dialing-codes).
	//
	// > The SendMessageToGlobe operation does not support sending text messages to the Chinese mainland.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8521245567****
	To *string `json:"To,omitempty" xml:"To,omitempty"`
	// The message type. Valid values:
	//
	// - OTP: verification code message.
	//
	// - NOTIFY: notification message.
	//
	// - MKT: promotional message.
	//
	// example:
	//
	// NOTIFY
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The validity period of the text message. Unit: seconds.
	//
	// example:
	//
	// 600
	ValidityPeriod *int64 `json:"ValidityPeriod,omitempty" xml:"ValidityPeriod,omitempty"`
}

func (s SendMessageToGlobeRequest) String() string {
	return dara.Prettify(s)
}

func (s SendMessageToGlobeRequest) GoString() string {
	return s.String()
}

func (s *SendMessageToGlobeRequest) GetChannelId() *string {
	return s.ChannelId
}

func (s *SendMessageToGlobeRequest) GetFrom() *string {
	return s.From
}

func (s *SendMessageToGlobeRequest) GetMessage() *string {
	return s.Message
}

func (s *SendMessageToGlobeRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *SendMessageToGlobeRequest) GetTo() *string {
	return s.To
}

func (s *SendMessageToGlobeRequest) GetType() *string {
	return s.Type
}

func (s *SendMessageToGlobeRequest) GetValidityPeriod() *int64 {
	return s.ValidityPeriod
}

func (s *SendMessageToGlobeRequest) SetChannelId(v string) *SendMessageToGlobeRequest {
	s.ChannelId = &v
	return s
}

func (s *SendMessageToGlobeRequest) SetFrom(v string) *SendMessageToGlobeRequest {
	s.From = &v
	return s
}

func (s *SendMessageToGlobeRequest) SetMessage(v string) *SendMessageToGlobeRequest {
	s.Message = &v
	return s
}

func (s *SendMessageToGlobeRequest) SetTaskId(v string) *SendMessageToGlobeRequest {
	s.TaskId = &v
	return s
}

func (s *SendMessageToGlobeRequest) SetTo(v string) *SendMessageToGlobeRequest {
	s.To = &v
	return s
}

func (s *SendMessageToGlobeRequest) SetType(v string) *SendMessageToGlobeRequest {
	s.Type = &v
	return s
}

func (s *SendMessageToGlobeRequest) SetValidityPeriod(v int64) *SendMessageToGlobeRequest {
	s.ValidityPeriod = &v
	return s
}

func (s *SendMessageToGlobeRequest) Validate() error {
	return dara.Validate(s)
}

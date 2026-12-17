// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSmsConversionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConversionTime(v int64) *SmsConversionRequest
	GetConversionTime() *int64
	SetDelivered(v bool) *SmsConversionRequest
	GetDelivered() *bool
	SetMessageId(v string) *SmsConversionRequest
	GetMessageId() *string
	SetTo(v string) *SmsConversionRequest
	GetTo() *string
}

type SmsConversionRequest struct {
	// The timestamp when the message was delivered to the recipient. The value must be a UNIX timestamp in milliseconds.
	//
	// - If you do not specify this parameter, the current timestamp is used by default.
	//
	// - If you specify this parameter, the timestamp must be later than the time when the message was sent and earlier than the current timestamp.
	//
	// example:
	//
	// 1349055900000
	ConversionTime *int64 `json:"ConversionTime,omitempty" xml:"ConversionTime,omitempty"`
	// Specifies whether the user replied to the message you sent. Set this parameter to true if the user replied to the message. Otherwise, set this parameter to false.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Delivered *bool `json:"Delivered,omitempty" xml:"Delivered,omitempty"`
	// The message ID.
	//
	// example:
	//
	// 1008030300****
	MessageId *string `json:"MessageId,omitempty" xml:"MessageId,omitempty"`
	// The phone number of the recipient. The number must be in the format of country code + phone number. For more information about country codes, see [Country codes](https://help.aliyun.com/document_detail/158400.html).
	//
	// example:
	//
	// 8521245567****
	To *string `json:"To,omitempty" xml:"To,omitempty"`
}

func (s SmsConversionRequest) String() string {
	return dara.Prettify(s)
}

func (s SmsConversionRequest) GoString() string {
	return s.String()
}

func (s *SmsConversionRequest) GetConversionTime() *int64 {
	return s.ConversionTime
}

func (s *SmsConversionRequest) GetDelivered() *bool {
	return s.Delivered
}

func (s *SmsConversionRequest) GetMessageId() *string {
	return s.MessageId
}

func (s *SmsConversionRequest) GetTo() *string {
	return s.To
}

func (s *SmsConversionRequest) SetConversionTime(v int64) *SmsConversionRequest {
	s.ConversionTime = &v
	return s
}

func (s *SmsConversionRequest) SetDelivered(v bool) *SmsConversionRequest {
	s.Delivered = &v
	return s
}

func (s *SmsConversionRequest) SetMessageId(v string) *SmsConversionRequest {
	s.MessageId = &v
	return s
}

func (s *SmsConversionRequest) SetTo(v string) *SmsConversionRequest {
	s.To = &v
	return s
}

func (s *SmsConversionRequest) Validate() error {
	return dara.Validate(s)
}

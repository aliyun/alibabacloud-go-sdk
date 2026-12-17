// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchSendMessageToGlobeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFailedList(v string) *BatchSendMessageToGlobeResponseBody
	GetFailedList() *string
	SetFrom(v string) *BatchSendMessageToGlobeResponseBody
	GetFrom() *string
	SetMessageIdList(v string) *BatchSendMessageToGlobeResponseBody
	GetMessageIdList() *string
	SetRequestId(v string) *BatchSendMessageToGlobeResponseBody
	GetRequestId() *string
	SetResponseCode(v string) *BatchSendMessageToGlobeResponseBody
	GetResponseCode() *string
	SetResponseDescription(v string) *BatchSendMessageToGlobeResponseBody
	GetResponseDescription() *string
	SetSuccessCount(v string) *BatchSendMessageToGlobeResponseBody
	GetSuccessCount() *string
}

type BatchSendMessageToGlobeResponseBody struct {
	// The list of numbers to which the text messages failed to be sent.
	//
	// example:
	//
	// ["931520581****","931530581****"]
	FailedList *string `json:"FailedList,omitempty" xml:"FailedList,omitempty"`
	// The sender ID. The value is the sender ID that you specified in the request.
	//
	// example:
	//
	// Alicloud321
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// The IDs of the messages that were successfully sent.
	//
	// example:
	//
	// ["123****","124****"]
	MessageIdList *string `json:"MessageIdList,omitempty" xml:"MessageIdList,omitempty"`
	// The request ID.
	//
	// example:
	//
	// F655A8D5-B967-440B-8683-DAD6FF8D28D3
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The response code. A value of OK indicates that the request is successful. For other error codes, see [Error codes](https://www.alibabacloud.com/help/zh/short-message-service/latest/error-codes).
	//
	// example:
	//
	// OK
	ResponseCode *string `json:"ResponseCode,omitempty" xml:"ResponseCode,omitempty"`
	// The description of the response code.
	//
	// example:
	//
	// The SMS Send Request was accepted
	ResponseDescription *string `json:"ResponseDescription,omitempty" xml:"ResponseDescription,omitempty"`
	// The number of text messages that were successfully sent.
	//
	// example:
	//
	// 2
	SuccessCount *string `json:"SuccessCount,omitempty" xml:"SuccessCount,omitempty"`
}

func (s BatchSendMessageToGlobeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BatchSendMessageToGlobeResponseBody) GoString() string {
	return s.String()
}

func (s *BatchSendMessageToGlobeResponseBody) GetFailedList() *string {
	return s.FailedList
}

func (s *BatchSendMessageToGlobeResponseBody) GetFrom() *string {
	return s.From
}

func (s *BatchSendMessageToGlobeResponseBody) GetMessageIdList() *string {
	return s.MessageIdList
}

func (s *BatchSendMessageToGlobeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BatchSendMessageToGlobeResponseBody) GetResponseCode() *string {
	return s.ResponseCode
}

func (s *BatchSendMessageToGlobeResponseBody) GetResponseDescription() *string {
	return s.ResponseDescription
}

func (s *BatchSendMessageToGlobeResponseBody) GetSuccessCount() *string {
	return s.SuccessCount
}

func (s *BatchSendMessageToGlobeResponseBody) SetFailedList(v string) *BatchSendMessageToGlobeResponseBody {
	s.FailedList = &v
	return s
}

func (s *BatchSendMessageToGlobeResponseBody) SetFrom(v string) *BatchSendMessageToGlobeResponseBody {
	s.From = &v
	return s
}

func (s *BatchSendMessageToGlobeResponseBody) SetMessageIdList(v string) *BatchSendMessageToGlobeResponseBody {
	s.MessageIdList = &v
	return s
}

func (s *BatchSendMessageToGlobeResponseBody) SetRequestId(v string) *BatchSendMessageToGlobeResponseBody {
	s.RequestId = &v
	return s
}

func (s *BatchSendMessageToGlobeResponseBody) SetResponseCode(v string) *BatchSendMessageToGlobeResponseBody {
	s.ResponseCode = &v
	return s
}

func (s *BatchSendMessageToGlobeResponseBody) SetResponseDescription(v string) *BatchSendMessageToGlobeResponseBody {
	s.ResponseDescription = &v
	return s
}

func (s *BatchSendMessageToGlobeResponseBody) SetSuccessCount(v string) *BatchSendMessageToGlobeResponseBody {
	s.SuccessCount = &v
	return s
}

func (s *BatchSendMessageToGlobeResponseBody) Validate() error {
	return dara.Validate(s)
}

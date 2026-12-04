// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentUsageMessagesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAgentUsageMessagesResponseBodyData) *ListAgentUsageMessagesResponseBody
	GetData() *ListAgentUsageMessagesResponseBodyData
	SetRequestId(v string) *ListAgentUsageMessagesResponseBody
	GetRequestId() *string
}

type ListAgentUsageMessagesResponseBody struct {
	// The settled message usage for the specified conversation. The usage type can be free, postpay, included, or mixed.
	Data *ListAgentUsageMessagesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The unique identifier of the API request.
	//
	// example:
	//
	// 20B57C06-AB61-4A87-9F43-D3AD4399319F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListAgentUsageMessagesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAgentUsageMessagesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAgentUsageMessagesResponseBody) GetData() *ListAgentUsageMessagesResponseBodyData {
	return s.Data
}

func (s *ListAgentUsageMessagesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAgentUsageMessagesResponseBody) SetData(v *ListAgentUsageMessagesResponseBodyData) *ListAgentUsageMessagesResponseBody {
	s.Data = v
	return s
}

func (s *ListAgentUsageMessagesResponseBody) SetRequestId(v string) *ListAgentUsageMessagesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAgentUsageMessagesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAgentUsageMessagesResponseBodyData struct {
	// The settled message usage records on the current page.
	Items []*ListAgentUsageMessagesResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The cursor for the next page. This parameter is empty when the end of the list is reached.
	//
	// example:
	//
	// 2026-12-02T08:15:42|7f4a9b2c-63de-4e81-9a27-5cb8d103e6f2
	NextCursor *string `json:"NextCursor,omitempty" xml:"NextCursor,omitempty"`
}

func (s ListAgentUsageMessagesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAgentUsageMessagesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAgentUsageMessagesResponseBodyData) GetItems() []*ListAgentUsageMessagesResponseBodyDataItems {
	return s.Items
}

func (s *ListAgentUsageMessagesResponseBodyData) GetNextCursor() *string {
	return s.NextCursor
}

func (s *ListAgentUsageMessagesResponseBodyData) SetItems(v []*ListAgentUsageMessagesResponseBodyDataItems) *ListAgentUsageMessagesResponseBodyData {
	s.Items = v
	return s
}

func (s *ListAgentUsageMessagesResponseBodyData) SetNextCursor(v string) *ListAgentUsageMessagesResponseBodyData {
	s.NextCursor = &v
	return s
}

func (s *ListAgentUsageMessagesResponseBodyData) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAgentUsageMessagesResponseBodyDataItems struct {
	// The UUID of the associated instant messaging (IM) channel. This parameter can be empty if there is no associated IM channel or if the channel is invisible to the caller.
	//
	// example:
	//
	// c72ca8e4-70f7-4a2a-9a09-c3c35c4738ec
	ChannelId *string `json:"ChannelId,omitempty" xml:"ChannelId,omitempty"`
	// The ID of the associated flow. This parameter can be empty if no visible association exists.
	//
	// example:
	//
	// flow-0bf1640de8714271a2d5
	FlowId *string `json:"FlowId,omitempty" xml:"FlowId,omitempty"`
	// The execution completion time corresponding to the most recent usage settlement for the record. The time is recorded in UTC, with the date and time separated by T. Fractional seconds are allowed, and the time zone suffix is omitted.
	//
	// example:
	//
	// 2026-12-02T08:15:42
	LastUsedAt *string `json:"LastUsedAt,omitempty" xml:"LastUsedAt,omitempty"`
	// The UUID of the message that generated the usage.
	//
	// example:
	//
	// 7f4a9b2c-63de-4e81-9a27-5cb8d103e6f2
	MessageId *string `json:"MessageId,omitempty" xml:"MessageId,omitempty"`
	// The list of model IDs that generated the usage.
	Models []*string `json:"Models,omitempty" xml:"Models,omitempty" type:"Repeated"`
	// The message source. A value of chat indicates a regular conversation, im indicates instant messaging, and scheduled_task indicates a scheduled task.
	//
	// example:
	//
	// im
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The settled usage for the record, in credits, rounded to one decimal place.
	//
	// example:
	//
	// 48.5
	TotalCredits *string `json:"TotalCredits,omitempty" xml:"TotalCredits,omitempty"`
	// The usage type. A value of free indicates free quota, postpay indicates pay-as-you-go, included indicates usage within a plan, and mixed indicates a combination of multiple usage types.
	//
	// example:
	//
	// free
	UsageType *string `json:"UsageType,omitempty" xml:"UsageType,omitempty"`
}

func (s ListAgentUsageMessagesResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListAgentUsageMessagesResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) GetChannelId() *string {
	return s.ChannelId
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) GetFlowId() *string {
	return s.FlowId
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) GetLastUsedAt() *string {
	return s.LastUsedAt
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) GetMessageId() *string {
	return s.MessageId
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) GetModels() []*string {
	return s.Models
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) GetSource() *string {
	return s.Source
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) GetTotalCredits() *string {
	return s.TotalCredits
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) GetUsageType() *string {
	return s.UsageType
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) SetChannelId(v string) *ListAgentUsageMessagesResponseBodyDataItems {
	s.ChannelId = &v
	return s
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) SetFlowId(v string) *ListAgentUsageMessagesResponseBodyDataItems {
	s.FlowId = &v
	return s
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) SetLastUsedAt(v string) *ListAgentUsageMessagesResponseBodyDataItems {
	s.LastUsedAt = &v
	return s
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) SetMessageId(v string) *ListAgentUsageMessagesResponseBodyDataItems {
	s.MessageId = &v
	return s
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) SetModels(v []*string) *ListAgentUsageMessagesResponseBodyDataItems {
	s.Models = v
	return s
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) SetSource(v string) *ListAgentUsageMessagesResponseBodyDataItems {
	s.Source = &v
	return s
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) SetTotalCredits(v string) *ListAgentUsageMessagesResponseBodyDataItems {
	s.TotalCredits = &v
	return s
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) SetUsageType(v string) *ListAgentUsageMessagesResponseBodyDataItems {
	s.UsageType = &v
	return s
}

func (s *ListAgentUsageMessagesResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}

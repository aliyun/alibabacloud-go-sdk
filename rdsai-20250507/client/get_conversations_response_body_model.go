// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetConversationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*GetConversationsResponseBodyData) *GetConversationsResponseBody
	GetData() []*GetConversationsResponseBodyData
	SetHasMore(v string) *GetConversationsResponseBody
	GetHasMore() *string
	SetLimit(v int64) *GetConversationsResponseBody
	GetLimit() *int64
	SetRequestId(v string) *GetConversationsResponseBody
	GetRequestId() *string
}

type GetConversationsResponseBody struct {
	// The request result.
	Data []*GetConversationsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// Indicates whether more pages exist.
	//
	// example:
	//
	// true
	HasMore *string `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// The Settings for the number of entries per page during paging in a paged query. Valid values: 1 to 100. Default value: 100.
	//
	// example:
	//
	// 100
	Limit *int64 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// FE9C65D7-930F-57A5-A207-8C396329****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetConversationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetConversationsResponseBody) GoString() string {
	return s.String()
}

func (s *GetConversationsResponseBody) GetData() []*GetConversationsResponseBodyData {
	return s.Data
}

func (s *GetConversationsResponseBody) GetHasMore() *string {
	return s.HasMore
}

func (s *GetConversationsResponseBody) GetLimit() *int64 {
	return s.Limit
}

func (s *GetConversationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetConversationsResponseBody) SetData(v []*GetConversationsResponseBodyData) *GetConversationsResponseBody {
	s.Data = v
	return s
}

func (s *GetConversationsResponseBody) SetHasMore(v string) *GetConversationsResponseBody {
	s.HasMore = &v
	return s
}

func (s *GetConversationsResponseBody) SetLimit(v int64) *GetConversationsResponseBody {
	s.Limit = &v
	return s
}

func (s *GetConversationsResponseBody) SetRequestId(v string) *GetConversationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetConversationsResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetConversationsResponseBodyData struct {
	// The creation time.
	//
	// example:
	//
	// 1764055092
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The ID of the historical conversation.
	//
	// example:
	//
	// 60b335ca-124d-4ee1-864b-de554987****
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The conversation introduction.
	//
	// example:
	//
	// Test searching for RDS resources
	Introduction *string `json:"Introduction,omitempty" xml:"Introduction,omitempty"`
	// The running status of the session.
	//
	// example:
	//
	// true
	IsRunning *bool `json:"IsRunning,omitempty" xml:"IsRunning,omitempty"`
	// The name of the historical conversation.
	//
	// example:
	//
	// Search for RDS resources
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the message that first triggered the scheduled task. This parameter is returned only when a scheduled task is specified.
	//
	// example:
	//
	// 7f4a9b2c-63de-4e81-9a27-5cb8d103e6f2
	ScheduledMessageId *string `json:"ScheduledMessageId,omitempty" xml:"ScheduledMessageId,omitempty"`
	// The trigger type of the first run of the scheduled task. This parameter is returned only when the task run record provides a trigger type.
	//
	// example:
	//
	// scheduled
	ScheduledTriggerType *string `json:"ScheduledTriggerType,omitempty" xml:"ScheduledTriggerType,omitempty"`
	// The session status.
	//
	// example:
	//
	// idle
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The update time.
	//
	// example:
	//
	// 1785919275
	UpdatedAt *string `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
}

func (s GetConversationsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetConversationsResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetConversationsResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetConversationsResponseBodyData) GetId() *string {
	return s.Id
}

func (s *GetConversationsResponseBodyData) GetIntroduction() *string {
	return s.Introduction
}

func (s *GetConversationsResponseBodyData) GetIsRunning() *bool {
	return s.IsRunning
}

func (s *GetConversationsResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetConversationsResponseBodyData) GetScheduledMessageId() *string {
	return s.ScheduledMessageId
}

func (s *GetConversationsResponseBodyData) GetScheduledTriggerType() *string {
	return s.ScheduledTriggerType
}

func (s *GetConversationsResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetConversationsResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetConversationsResponseBodyData) SetCreatedAt(v string) *GetConversationsResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetConversationsResponseBodyData) SetId(v string) *GetConversationsResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetConversationsResponseBodyData) SetIntroduction(v string) *GetConversationsResponseBodyData {
	s.Introduction = &v
	return s
}

func (s *GetConversationsResponseBodyData) SetIsRunning(v bool) *GetConversationsResponseBodyData {
	s.IsRunning = &v
	return s
}

func (s *GetConversationsResponseBodyData) SetName(v string) *GetConversationsResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetConversationsResponseBodyData) SetScheduledMessageId(v string) *GetConversationsResponseBodyData {
	s.ScheduledMessageId = &v
	return s
}

func (s *GetConversationsResponseBodyData) SetScheduledTriggerType(v string) *GetConversationsResponseBodyData {
	s.ScheduledTriggerType = &v
	return s
}

func (s *GetConversationsResponseBodyData) SetStatus(v string) *GetConversationsResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetConversationsResponseBodyData) SetUpdatedAt(v string) *GetConversationsResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetConversationsResponseBodyData) Validate() error {
	return dara.Validate(s)
}

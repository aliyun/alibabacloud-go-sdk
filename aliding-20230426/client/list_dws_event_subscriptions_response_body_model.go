// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDwsEventSubscriptionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetHasMore(v bool) *ListDwsEventSubscriptionsResponseBody
	GetHasMore() *bool
	SetItems(v []*ListDwsEventSubscriptionsResponseBodyItems) *ListDwsEventSubscriptionsResponseBody
	GetItems() []*ListDwsEventSubscriptionsResponseBodyItems
	SetNextCursorId(v int64) *ListDwsEventSubscriptionsResponseBody
	GetNextCursorId() *int64
	SetRequestId(v string) *ListDwsEventSubscriptionsResponseBody
	GetRequestId() *string
}

type ListDwsEventSubscriptionsResponseBody struct {
	// example:
	//
	// true
	HasMore *bool                                         `json:"hasMore,omitempty" xml:"hasMore,omitempty"`
	Items   []*ListDwsEventSubscriptionsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// example:
	//
	// 2
	NextCursorId *int64 `json:"nextCursorId,omitempty" xml:"nextCursorId,omitempty"`
	// example:
	//
	// 0FAAEC9C-C6C8-5C87-AF8E-1195889BBXXX
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListDwsEventSubscriptionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDwsEventSubscriptionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListDwsEventSubscriptionsResponseBody) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListDwsEventSubscriptionsResponseBody) GetItems() []*ListDwsEventSubscriptionsResponseBodyItems {
	return s.Items
}

func (s *ListDwsEventSubscriptionsResponseBody) GetNextCursorId() *int64 {
	return s.NextCursorId
}

func (s *ListDwsEventSubscriptionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDwsEventSubscriptionsResponseBody) SetHasMore(v bool) *ListDwsEventSubscriptionsResponseBody {
	s.HasMore = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBody) SetItems(v []*ListDwsEventSubscriptionsResponseBodyItems) *ListDwsEventSubscriptionsResponseBody {
	s.Items = v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBody) SetNextCursorId(v int64) *ListDwsEventSubscriptionsResponseBody {
	s.NextCursorId = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBody) SetRequestId(v string) *ListDwsEventSubscriptionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBody) Validate() error {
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

type ListDwsEventSubscriptionsResponseBodyItems struct {
	// example:
	//
	// 1
	ActiveItemCount *int32 `json:"activeItemCount,omitempty" xml:"activeItemCount,omitempty"`
	// example:
	//
	// user_im_message_receive_group
	EventKey *string `json:"eventKey,omitempty" xml:"eventKey,omitempty"`
	// example:
	//
	// 1797925556000
	GmtCreate *int64 `json:"gmtCreate,omitempty" xml:"gmtCreate,omitempty"`
	// example:
	//
	// 1797926002000
	GmtModified *int64                                             `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	Items       []*ListDwsEventSubscriptionsResponseBodyItemsItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// example:
	//
	// ACTIVE
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// example:
	//
	// asub_7c8b6e4f574c40acb1be73580cb29041
	SubscriptionId *string `json:"subscriptionId,omitempty" xml:"subscriptionId,omitempty"`
	// example:
	//
	// 2
	TotalItemCount *int32 `json:"totalItemCount,omitempty" xml:"totalItemCount,omitempty"`
	// example:
	//
	// 375509
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s ListDwsEventSubscriptionsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListDwsEventSubscriptionsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) GetActiveItemCount() *int32 {
	return s.ActiveItemCount
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) GetEventKey() *string {
	return s.EventKey
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) GetGmtModified() *int64 {
	return s.GmtModified
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) GetItems() []*ListDwsEventSubscriptionsResponseBodyItemsItems {
	return s.Items
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) GetState() *string {
	return s.State
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) GetSubscriptionId() *string {
	return s.SubscriptionId
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) GetTotalItemCount() *int32 {
	return s.TotalItemCount
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) GetUserId() *string {
	return s.UserId
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) SetActiveItemCount(v int32) *ListDwsEventSubscriptionsResponseBodyItems {
	s.ActiveItemCount = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) SetEventKey(v string) *ListDwsEventSubscriptionsResponseBodyItems {
	s.EventKey = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) SetGmtCreate(v int64) *ListDwsEventSubscriptionsResponseBodyItems {
	s.GmtCreate = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) SetGmtModified(v int64) *ListDwsEventSubscriptionsResponseBodyItems {
	s.GmtModified = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) SetItems(v []*ListDwsEventSubscriptionsResponseBodyItemsItems) *ListDwsEventSubscriptionsResponseBodyItems {
	s.Items = v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) SetState(v string) *ListDwsEventSubscriptionsResponseBodyItems {
	s.State = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) SetSubscriptionId(v string) *ListDwsEventSubscriptionsResponseBodyItems {
	s.SubscriptionId = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) SetTotalItemCount(v int32) *ListDwsEventSubscriptionsResponseBodyItems {
	s.TotalItemCount = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) SetUserId(v string) *ListDwsEventSubscriptionsResponseBodyItems {
	s.UserId = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItems) Validate() error {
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

type ListDwsEventSubscriptionsResponseBodyItemsItems struct {
	// example:
	//
	// APP_UNSUBSCRIBE
	CancelReason *string `json:"cancelReason,omitempty" xml:"cancelReason,omitempty"`
	// example:
	//
	// {"openConversationId":"cid+H54/dXSvbqLg3j1J560qw=="}
	FilterRule *string `json:"filterRule,omitempty" xml:"filterRule,omitempty"`
	// example:
	//
	// 1797925556000
	GmtCreate *int64 `json:"gmtCreate,omitempty" xml:"gmtCreate,omitempty"`
	// example:
	//
	// 1797925936000
	GmtModified *int64 `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	// example:
	//
	// ACTIVE
	State *string `json:"state,omitempty" xml:"state,omitempty"`
}

func (s ListDwsEventSubscriptionsResponseBodyItemsItems) String() string {
	return dara.Prettify(s)
}

func (s ListDwsEventSubscriptionsResponseBodyItemsItems) GoString() string {
	return s.String()
}

func (s *ListDwsEventSubscriptionsResponseBodyItemsItems) GetCancelReason() *string {
	return s.CancelReason
}

func (s *ListDwsEventSubscriptionsResponseBodyItemsItems) GetFilterRule() *string {
	return s.FilterRule
}

func (s *ListDwsEventSubscriptionsResponseBodyItemsItems) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *ListDwsEventSubscriptionsResponseBodyItemsItems) GetGmtModified() *int64 {
	return s.GmtModified
}

func (s *ListDwsEventSubscriptionsResponseBodyItemsItems) GetState() *string {
	return s.State
}

func (s *ListDwsEventSubscriptionsResponseBodyItemsItems) SetCancelReason(v string) *ListDwsEventSubscriptionsResponseBodyItemsItems {
	s.CancelReason = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItemsItems) SetFilterRule(v string) *ListDwsEventSubscriptionsResponseBodyItemsItems {
	s.FilterRule = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItemsItems) SetGmtCreate(v int64) *ListDwsEventSubscriptionsResponseBodyItemsItems {
	s.GmtCreate = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItemsItems) SetGmtModified(v int64) *ListDwsEventSubscriptionsResponseBodyItemsItems {
	s.GmtModified = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItemsItems) SetState(v string) *ListDwsEventSubscriptionsResponseBodyItemsItems {
	s.State = &v
	return s
}

func (s *ListDwsEventSubscriptionsResponseBodyItemsItems) Validate() error {
	return dara.Validate(s)
}

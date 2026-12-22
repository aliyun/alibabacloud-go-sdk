// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDwsEventSubscriptionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetActiveItemCount(v int32) *GetDwsEventSubscriptionResponseBody
	GetActiveItemCount() *int32
	SetEventKey(v string) *GetDwsEventSubscriptionResponseBody
	GetEventKey() *string
	SetGmtCreate(v int64) *GetDwsEventSubscriptionResponseBody
	GetGmtCreate() *int64
	SetGmtModified(v int64) *GetDwsEventSubscriptionResponseBody
	GetGmtModified() *int64
	SetItems(v []*GetDwsEventSubscriptionResponseBodyItems) *GetDwsEventSubscriptionResponseBody
	GetItems() []*GetDwsEventSubscriptionResponseBodyItems
	SetRequestId(v string) *GetDwsEventSubscriptionResponseBody
	GetRequestId() *string
	SetState(v string) *GetDwsEventSubscriptionResponseBody
	GetState() *string
	SetSubscriptionId(v string) *GetDwsEventSubscriptionResponseBody
	GetSubscriptionId() *string
	SetTotalItemCount(v int32) *GetDwsEventSubscriptionResponseBody
	GetTotalItemCount() *int32
	SetUserId(v string) *GetDwsEventSubscriptionResponseBody
	GetUserId() *string
}

type GetDwsEventSubscriptionResponseBody struct {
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
	GmtModified *int64                                      `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	Items       []*GetDwsEventSubscriptionResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// example:
	//
	// 0FAAEC9C-C6C8-5C87-AF8E-1195889BBXXX
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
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

func (s GetDwsEventSubscriptionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDwsEventSubscriptionResponseBody) GoString() string {
	return s.String()
}

func (s *GetDwsEventSubscriptionResponseBody) GetActiveItemCount() *int32 {
	return s.ActiveItemCount
}

func (s *GetDwsEventSubscriptionResponseBody) GetEventKey() *string {
	return s.EventKey
}

func (s *GetDwsEventSubscriptionResponseBody) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *GetDwsEventSubscriptionResponseBody) GetGmtModified() *int64 {
	return s.GmtModified
}

func (s *GetDwsEventSubscriptionResponseBody) GetItems() []*GetDwsEventSubscriptionResponseBodyItems {
	return s.Items
}

func (s *GetDwsEventSubscriptionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDwsEventSubscriptionResponseBody) GetState() *string {
	return s.State
}

func (s *GetDwsEventSubscriptionResponseBody) GetSubscriptionId() *string {
	return s.SubscriptionId
}

func (s *GetDwsEventSubscriptionResponseBody) GetTotalItemCount() *int32 {
	return s.TotalItemCount
}

func (s *GetDwsEventSubscriptionResponseBody) GetUserId() *string {
	return s.UserId
}

func (s *GetDwsEventSubscriptionResponseBody) SetActiveItemCount(v int32) *GetDwsEventSubscriptionResponseBody {
	s.ActiveItemCount = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBody) SetEventKey(v string) *GetDwsEventSubscriptionResponseBody {
	s.EventKey = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBody) SetGmtCreate(v int64) *GetDwsEventSubscriptionResponseBody {
	s.GmtCreate = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBody) SetGmtModified(v int64) *GetDwsEventSubscriptionResponseBody {
	s.GmtModified = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBody) SetItems(v []*GetDwsEventSubscriptionResponseBodyItems) *GetDwsEventSubscriptionResponseBody {
	s.Items = v
	return s
}

func (s *GetDwsEventSubscriptionResponseBody) SetRequestId(v string) *GetDwsEventSubscriptionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBody) SetState(v string) *GetDwsEventSubscriptionResponseBody {
	s.State = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBody) SetSubscriptionId(v string) *GetDwsEventSubscriptionResponseBody {
	s.SubscriptionId = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBody) SetTotalItemCount(v int32) *GetDwsEventSubscriptionResponseBody {
	s.TotalItemCount = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBody) SetUserId(v string) *GetDwsEventSubscriptionResponseBody {
	s.UserId = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBody) Validate() error {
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

type GetDwsEventSubscriptionResponseBodyItems struct {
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

func (s GetDwsEventSubscriptionResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s GetDwsEventSubscriptionResponseBodyItems) GoString() string {
	return s.String()
}

func (s *GetDwsEventSubscriptionResponseBodyItems) GetCancelReason() *string {
	return s.CancelReason
}

func (s *GetDwsEventSubscriptionResponseBodyItems) GetFilterRule() *string {
	return s.FilterRule
}

func (s *GetDwsEventSubscriptionResponseBodyItems) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *GetDwsEventSubscriptionResponseBodyItems) GetGmtModified() *int64 {
	return s.GmtModified
}

func (s *GetDwsEventSubscriptionResponseBodyItems) GetState() *string {
	return s.State
}

func (s *GetDwsEventSubscriptionResponseBodyItems) SetCancelReason(v string) *GetDwsEventSubscriptionResponseBodyItems {
	s.CancelReason = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBodyItems) SetFilterRule(v string) *GetDwsEventSubscriptionResponseBodyItems {
	s.FilterRule = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBodyItems) SetGmtCreate(v int64) *GetDwsEventSubscriptionResponseBodyItems {
	s.GmtCreate = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBodyItems) SetGmtModified(v int64) *GetDwsEventSubscriptionResponseBodyItems {
	s.GmtModified = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBodyItems) SetState(v string) *GetDwsEventSubscriptionResponseBodyItems {
	s.State = &v
	return s
}

func (s *GetDwsEventSubscriptionResponseBodyItems) Validate() error {
	return dara.Validate(s)
}

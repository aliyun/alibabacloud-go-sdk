// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnsubscribeDwsEventResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCancelledCount(v int32) *UnsubscribeDwsEventResponseBody
	GetCancelledCount() *int32
	SetFailedCount(v int32) *UnsubscribeDwsEventResponseBody
	GetFailedCount() *int32
	SetItems(v []*UnsubscribeDwsEventResponseBodyItems) *UnsubscribeDwsEventResponseBody
	GetItems() []*UnsubscribeDwsEventResponseBodyItems
	SetRemainingActiveCount(v int32) *UnsubscribeDwsEventResponseBody
	GetRemainingActiveCount() *int32
	SetRequestId(v string) *UnsubscribeDwsEventResponseBody
	GetRequestId() *string
	SetState(v string) *UnsubscribeDwsEventResponseBody
	GetState() *string
	SetSubscriptionId(v string) *UnsubscribeDwsEventResponseBody
	GetSubscriptionId() *string
	SetTotalCount(v int32) *UnsubscribeDwsEventResponseBody
	GetTotalCount() *int32
}

type UnsubscribeDwsEventResponseBody struct {
	// example:
	//
	// 1
	CancelledCount *int32 `json:"cancelledCount,omitempty" xml:"cancelledCount,omitempty"`
	// example:
	//
	// 0
	FailedCount *int32                                  `json:"failedCount,omitempty" xml:"failedCount,omitempty"`
	Items       []*UnsubscribeDwsEventResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// example:
	//
	// 0
	RemainingActiveCount *int32 `json:"remainingActiveCount,omitempty" xml:"remainingActiveCount,omitempty"`
	// example:
	//
	// 0FAAEC9C-C6C8-5C87-AF8E-1195889BBXXX
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// example:
	//
	// CANCELLED
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// example:
	//
	// asub_7c8b6e4f574c40acb1be73580cb29041
	SubscriptionId *string `json:"subscriptionId,omitempty" xml:"subscriptionId,omitempty"`
	// example:
	//
	// 1
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s UnsubscribeDwsEventResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UnsubscribeDwsEventResponseBody) GoString() string {
	return s.String()
}

func (s *UnsubscribeDwsEventResponseBody) GetCancelledCount() *int32 {
	return s.CancelledCount
}

func (s *UnsubscribeDwsEventResponseBody) GetFailedCount() *int32 {
	return s.FailedCount
}

func (s *UnsubscribeDwsEventResponseBody) GetItems() []*UnsubscribeDwsEventResponseBodyItems {
	return s.Items
}

func (s *UnsubscribeDwsEventResponseBody) GetRemainingActiveCount() *int32 {
	return s.RemainingActiveCount
}

func (s *UnsubscribeDwsEventResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UnsubscribeDwsEventResponseBody) GetState() *string {
	return s.State
}

func (s *UnsubscribeDwsEventResponseBody) GetSubscriptionId() *string {
	return s.SubscriptionId
}

func (s *UnsubscribeDwsEventResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *UnsubscribeDwsEventResponseBody) SetCancelledCount(v int32) *UnsubscribeDwsEventResponseBody {
	s.CancelledCount = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBody) SetFailedCount(v int32) *UnsubscribeDwsEventResponseBody {
	s.FailedCount = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBody) SetItems(v []*UnsubscribeDwsEventResponseBodyItems) *UnsubscribeDwsEventResponseBody {
	s.Items = v
	return s
}

func (s *UnsubscribeDwsEventResponseBody) SetRemainingActiveCount(v int32) *UnsubscribeDwsEventResponseBody {
	s.RemainingActiveCount = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBody) SetRequestId(v string) *UnsubscribeDwsEventResponseBody {
	s.RequestId = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBody) SetState(v string) *UnsubscribeDwsEventResponseBody {
	s.State = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBody) SetSubscriptionId(v string) *UnsubscribeDwsEventResponseBody {
	s.SubscriptionId = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBody) SetTotalCount(v int32) *UnsubscribeDwsEventResponseBody {
	s.TotalCount = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBody) Validate() error {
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

type UnsubscribeDwsEventResponseBodyItems struct {
	Condition *UnsubscribeDwsEventResponseBodyItemsCondition `json:"condition,omitempty" xml:"condition,omitempty" type:"Struct"`
	// example:
	//
	// UNSUBSCRIBE_FAILED
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// example:
	//
	// {"openConversationId":"cid+H54/dXSvbqLg3j1J560qw=="}
	FilterRule *string `json:"filterRule,omitempty" xml:"filterRule,omitempty"`
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UnsubscribeDwsEventResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s UnsubscribeDwsEventResponseBodyItems) GoString() string {
	return s.String()
}

func (s *UnsubscribeDwsEventResponseBodyItems) GetCondition() *UnsubscribeDwsEventResponseBodyItemsCondition {
	return s.Condition
}

func (s *UnsubscribeDwsEventResponseBodyItems) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *UnsubscribeDwsEventResponseBodyItems) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *UnsubscribeDwsEventResponseBodyItems) GetFilterRule() *string {
	return s.FilterRule
}

func (s *UnsubscribeDwsEventResponseBodyItems) GetSuccess() *bool {
	return s.Success
}

func (s *UnsubscribeDwsEventResponseBodyItems) SetCondition(v *UnsubscribeDwsEventResponseBodyItemsCondition) *UnsubscribeDwsEventResponseBodyItems {
	s.Condition = v
	return s
}

func (s *UnsubscribeDwsEventResponseBodyItems) SetErrorCode(v string) *UnsubscribeDwsEventResponseBodyItems {
	s.ErrorCode = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBodyItems) SetErrorMsg(v string) *UnsubscribeDwsEventResponseBodyItems {
	s.ErrorMsg = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBodyItems) SetFilterRule(v string) *UnsubscribeDwsEventResponseBodyItems {
	s.FilterRule = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBodyItems) SetSuccess(v bool) *UnsubscribeDwsEventResponseBodyItems {
	s.Success = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBodyItems) Validate() error {
	if s.Condition != nil {
		if err := s.Condition.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UnsubscribeDwsEventResponseBodyItemsCondition struct {
	// example:
	//
	// ["primary"]
	CalendarIds []*string `json:"calendarIds,omitempty" xml:"calendarIds,omitempty" type:"Repeated"`
	// example:
	//
	// ["eventCreated","eventUpdated"]
	ChangeTypes []*string `json:"changeTypes,omitempty" xml:"changeTypes,omitempty" type:"Repeated"`
	// example:
	//
	// cid+H54/dXSvbqLg3j1J560qw==
	OpenConversationId *string `json:"openConversationId,omitempty" xml:"openConversationId,omitempty"`
	// example:
	//
	// dentryUuid_xxx
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// example:
	//
	// team_file
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
	// example:
	//
	// ["creator","executor"]
	RoleTypes []*string `json:"roleTypes,omitempty" xml:"roleTypes,omitempty" type:"Repeated"`
	// example:
	//
	// 363784
	TargetUserId *string `json:"targetUserId,omitempty" xml:"targetUserId,omitempty"`
}

func (s UnsubscribeDwsEventResponseBodyItemsCondition) String() string {
	return dara.Prettify(s)
}

func (s UnsubscribeDwsEventResponseBodyItemsCondition) GoString() string {
	return s.String()
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) GetCalendarIds() []*string {
	return s.CalendarIds
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) GetChangeTypes() []*string {
	return s.ChangeTypes
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) GetOpenConversationId() *string {
	return s.OpenConversationId
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) GetResourceId() *string {
	return s.ResourceId
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) GetResourceType() *string {
	return s.ResourceType
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) GetRoleTypes() []*string {
	return s.RoleTypes
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) GetTargetUserId() *string {
	return s.TargetUserId
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) SetCalendarIds(v []*string) *UnsubscribeDwsEventResponseBodyItemsCondition {
	s.CalendarIds = v
	return s
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) SetChangeTypes(v []*string) *UnsubscribeDwsEventResponseBodyItemsCondition {
	s.ChangeTypes = v
	return s
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) SetOpenConversationId(v string) *UnsubscribeDwsEventResponseBodyItemsCondition {
	s.OpenConversationId = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) SetResourceId(v string) *UnsubscribeDwsEventResponseBodyItemsCondition {
	s.ResourceId = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) SetResourceType(v string) *UnsubscribeDwsEventResponseBodyItemsCondition {
	s.ResourceType = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) SetRoleTypes(v []*string) *UnsubscribeDwsEventResponseBodyItemsCondition {
	s.RoleTypes = v
	return s
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) SetTargetUserId(v string) *UnsubscribeDwsEventResponseBodyItemsCondition {
	s.TargetUserId = &v
	return s
}

func (s *UnsubscribeDwsEventResponseBodyItemsCondition) Validate() error {
	return dara.Validate(s)
}

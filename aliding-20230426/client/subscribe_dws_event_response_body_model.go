// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubscribeDwsEventResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEventKey(v string) *SubscribeDwsEventResponseBody
	GetEventKey() *string
	SetFailedCount(v int32) *SubscribeDwsEventResponseBody
	GetFailedCount() *int32
	SetItems(v []*SubscribeDwsEventResponseBodyItems) *SubscribeDwsEventResponseBody
	GetItems() []*SubscribeDwsEventResponseBodyItems
	SetRequestId(v string) *SubscribeDwsEventResponseBody
	GetRequestId() *string
	SetState(v string) *SubscribeDwsEventResponseBody
	GetState() *string
	SetSubscriptionId(v string) *SubscribeDwsEventResponseBody
	GetSubscriptionId() *string
	SetSuccessCount(v int32) *SubscribeDwsEventResponseBody
	GetSuccessCount() *int32
	SetTotalCount(v int32) *SubscribeDwsEventResponseBody
	GetTotalCount() *int32
	SetUserId(v string) *SubscribeDwsEventResponseBody
	GetUserId() *string
}

type SubscribeDwsEventResponseBody struct {
	// example:
	//
	// user_im_message_receive_group
	EventKey *string `json:"eventKey,omitempty" xml:"eventKey,omitempty"`
	// example:
	//
	// 0
	FailedCount *int32                                `json:"failedCount,omitempty" xml:"failedCount,omitempty"`
	Items       []*SubscribeDwsEventResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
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
	SuccessCount *int32 `json:"successCount,omitempty" xml:"successCount,omitempty"`
	// example:
	//
	// 2
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
	// example:
	//
	// 375509
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s SubscribeDwsEventResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubscribeDwsEventResponseBody) GoString() string {
	return s.String()
}

func (s *SubscribeDwsEventResponseBody) GetEventKey() *string {
	return s.EventKey
}

func (s *SubscribeDwsEventResponseBody) GetFailedCount() *int32 {
	return s.FailedCount
}

func (s *SubscribeDwsEventResponseBody) GetItems() []*SubscribeDwsEventResponseBodyItems {
	return s.Items
}

func (s *SubscribeDwsEventResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubscribeDwsEventResponseBody) GetState() *string {
	return s.State
}

func (s *SubscribeDwsEventResponseBody) GetSubscriptionId() *string {
	return s.SubscriptionId
}

func (s *SubscribeDwsEventResponseBody) GetSuccessCount() *int32 {
	return s.SuccessCount
}

func (s *SubscribeDwsEventResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *SubscribeDwsEventResponseBody) GetUserId() *string {
	return s.UserId
}

func (s *SubscribeDwsEventResponseBody) SetEventKey(v string) *SubscribeDwsEventResponseBody {
	s.EventKey = &v
	return s
}

func (s *SubscribeDwsEventResponseBody) SetFailedCount(v int32) *SubscribeDwsEventResponseBody {
	s.FailedCount = &v
	return s
}

func (s *SubscribeDwsEventResponseBody) SetItems(v []*SubscribeDwsEventResponseBodyItems) *SubscribeDwsEventResponseBody {
	s.Items = v
	return s
}

func (s *SubscribeDwsEventResponseBody) SetRequestId(v string) *SubscribeDwsEventResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubscribeDwsEventResponseBody) SetState(v string) *SubscribeDwsEventResponseBody {
	s.State = &v
	return s
}

func (s *SubscribeDwsEventResponseBody) SetSubscriptionId(v string) *SubscribeDwsEventResponseBody {
	s.SubscriptionId = &v
	return s
}

func (s *SubscribeDwsEventResponseBody) SetSuccessCount(v int32) *SubscribeDwsEventResponseBody {
	s.SuccessCount = &v
	return s
}

func (s *SubscribeDwsEventResponseBody) SetTotalCount(v int32) *SubscribeDwsEventResponseBody {
	s.TotalCount = &v
	return s
}

func (s *SubscribeDwsEventResponseBody) SetUserId(v string) *SubscribeDwsEventResponseBody {
	s.UserId = &v
	return s
}

func (s *SubscribeDwsEventResponseBody) Validate() error {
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

type SubscribeDwsEventResponseBodyItems struct {
	Condition *SubscribeDwsEventResponseBodyItemsCondition `json:"condition,omitempty" xml:"condition,omitempty" type:"Struct"`
	// example:
	//
	// SUBSCRIBE_FAILED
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

func (s SubscribeDwsEventResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s SubscribeDwsEventResponseBodyItems) GoString() string {
	return s.String()
}

func (s *SubscribeDwsEventResponseBodyItems) GetCondition() *SubscribeDwsEventResponseBodyItemsCondition {
	return s.Condition
}

func (s *SubscribeDwsEventResponseBodyItems) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *SubscribeDwsEventResponseBodyItems) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *SubscribeDwsEventResponseBodyItems) GetFilterRule() *string {
	return s.FilterRule
}

func (s *SubscribeDwsEventResponseBodyItems) GetSuccess() *bool {
	return s.Success
}

func (s *SubscribeDwsEventResponseBodyItems) SetCondition(v *SubscribeDwsEventResponseBodyItemsCondition) *SubscribeDwsEventResponseBodyItems {
	s.Condition = v
	return s
}

func (s *SubscribeDwsEventResponseBodyItems) SetErrorCode(v string) *SubscribeDwsEventResponseBodyItems {
	s.ErrorCode = &v
	return s
}

func (s *SubscribeDwsEventResponseBodyItems) SetErrorMsg(v string) *SubscribeDwsEventResponseBodyItems {
	s.ErrorMsg = &v
	return s
}

func (s *SubscribeDwsEventResponseBodyItems) SetFilterRule(v string) *SubscribeDwsEventResponseBodyItems {
	s.FilterRule = &v
	return s
}

func (s *SubscribeDwsEventResponseBodyItems) SetSuccess(v bool) *SubscribeDwsEventResponseBodyItems {
	s.Success = &v
	return s
}

func (s *SubscribeDwsEventResponseBodyItems) Validate() error {
	if s.Condition != nil {
		if err := s.Condition.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubscribeDwsEventResponseBodyItemsCondition struct {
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

func (s SubscribeDwsEventResponseBodyItemsCondition) String() string {
	return dara.Prettify(s)
}

func (s SubscribeDwsEventResponseBodyItemsCondition) GoString() string {
	return s.String()
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) GetCalendarIds() []*string {
	return s.CalendarIds
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) GetChangeTypes() []*string {
	return s.ChangeTypes
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) GetOpenConversationId() *string {
	return s.OpenConversationId
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) GetResourceId() *string {
	return s.ResourceId
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) GetResourceType() *string {
	return s.ResourceType
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) GetRoleTypes() []*string {
	return s.RoleTypes
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) GetTargetUserId() *string {
	return s.TargetUserId
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) SetCalendarIds(v []*string) *SubscribeDwsEventResponseBodyItemsCondition {
	s.CalendarIds = v
	return s
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) SetChangeTypes(v []*string) *SubscribeDwsEventResponseBodyItemsCondition {
	s.ChangeTypes = v
	return s
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) SetOpenConversationId(v string) *SubscribeDwsEventResponseBodyItemsCondition {
	s.OpenConversationId = &v
	return s
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) SetResourceId(v string) *SubscribeDwsEventResponseBodyItemsCondition {
	s.ResourceId = &v
	return s
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) SetResourceType(v string) *SubscribeDwsEventResponseBodyItemsCondition {
	s.ResourceType = &v
	return s
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) SetRoleTypes(v []*string) *SubscribeDwsEventResponseBodyItemsCondition {
	s.RoleTypes = v
	return s
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) SetTargetUserId(v string) *SubscribeDwsEventResponseBodyItemsCondition {
	s.TargetUserId = &v
	return s
}

func (s *SubscribeDwsEventResponseBodyItemsCondition) Validate() error {
	return dara.Validate(s)
}

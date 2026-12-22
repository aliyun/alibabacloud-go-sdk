// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnsubscribeDwsEventRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilterConditions(v []*UnsubscribeDwsEventRequestFilterConditions) *UnsubscribeDwsEventRequest
	GetFilterConditions() []*UnsubscribeDwsEventRequestFilterConditions
	SetSubscriptionId(v string) *UnsubscribeDwsEventRequest
	GetSubscriptionId() *string
}

type UnsubscribeDwsEventRequest struct {
	FilterConditions []*UnsubscribeDwsEventRequestFilterConditions `json:"filterConditions,omitempty" xml:"filterConditions,omitempty" type:"Repeated"`
	// This parameter is required.
	//
	// example:
	//
	// asub_7c8b6e4f574c40acb1be73580cb29041
	SubscriptionId *string `json:"subscriptionId,omitempty" xml:"subscriptionId,omitempty"`
}

func (s UnsubscribeDwsEventRequest) String() string {
	return dara.Prettify(s)
}

func (s UnsubscribeDwsEventRequest) GoString() string {
	return s.String()
}

func (s *UnsubscribeDwsEventRequest) GetFilterConditions() []*UnsubscribeDwsEventRequestFilterConditions {
	return s.FilterConditions
}

func (s *UnsubscribeDwsEventRequest) GetSubscriptionId() *string {
	return s.SubscriptionId
}

func (s *UnsubscribeDwsEventRequest) SetFilterConditions(v []*UnsubscribeDwsEventRequestFilterConditions) *UnsubscribeDwsEventRequest {
	s.FilterConditions = v
	return s
}

func (s *UnsubscribeDwsEventRequest) SetSubscriptionId(v string) *UnsubscribeDwsEventRequest {
	s.SubscriptionId = &v
	return s
}

func (s *UnsubscribeDwsEventRequest) Validate() error {
	if s.FilterConditions != nil {
		for _, item := range s.FilterConditions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UnsubscribeDwsEventRequestFilterConditions struct {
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

func (s UnsubscribeDwsEventRequestFilterConditions) String() string {
	return dara.Prettify(s)
}

func (s UnsubscribeDwsEventRequestFilterConditions) GoString() string {
	return s.String()
}

func (s *UnsubscribeDwsEventRequestFilterConditions) GetCalendarIds() []*string {
	return s.CalendarIds
}

func (s *UnsubscribeDwsEventRequestFilterConditions) GetChangeTypes() []*string {
	return s.ChangeTypes
}

func (s *UnsubscribeDwsEventRequestFilterConditions) GetOpenConversationId() *string {
	return s.OpenConversationId
}

func (s *UnsubscribeDwsEventRequestFilterConditions) GetResourceId() *string {
	return s.ResourceId
}

func (s *UnsubscribeDwsEventRequestFilterConditions) GetResourceType() *string {
	return s.ResourceType
}

func (s *UnsubscribeDwsEventRequestFilterConditions) GetRoleTypes() []*string {
	return s.RoleTypes
}

func (s *UnsubscribeDwsEventRequestFilterConditions) GetTargetUserId() *string {
	return s.TargetUserId
}

func (s *UnsubscribeDwsEventRequestFilterConditions) SetCalendarIds(v []*string) *UnsubscribeDwsEventRequestFilterConditions {
	s.CalendarIds = v
	return s
}

func (s *UnsubscribeDwsEventRequestFilterConditions) SetChangeTypes(v []*string) *UnsubscribeDwsEventRequestFilterConditions {
	s.ChangeTypes = v
	return s
}

func (s *UnsubscribeDwsEventRequestFilterConditions) SetOpenConversationId(v string) *UnsubscribeDwsEventRequestFilterConditions {
	s.OpenConversationId = &v
	return s
}

func (s *UnsubscribeDwsEventRequestFilterConditions) SetResourceId(v string) *UnsubscribeDwsEventRequestFilterConditions {
	s.ResourceId = &v
	return s
}

func (s *UnsubscribeDwsEventRequestFilterConditions) SetResourceType(v string) *UnsubscribeDwsEventRequestFilterConditions {
	s.ResourceType = &v
	return s
}

func (s *UnsubscribeDwsEventRequestFilterConditions) SetRoleTypes(v []*string) *UnsubscribeDwsEventRequestFilterConditions {
	s.RoleTypes = v
	return s
}

func (s *UnsubscribeDwsEventRequestFilterConditions) SetTargetUserId(v string) *UnsubscribeDwsEventRequestFilterConditions {
	s.TargetUserId = &v
	return s
}

func (s *UnsubscribeDwsEventRequestFilterConditions) Validate() error {
	return dara.Validate(s)
}

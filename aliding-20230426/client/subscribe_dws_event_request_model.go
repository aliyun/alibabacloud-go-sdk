// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubscribeDwsEventRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *SubscribeDwsEventRequest
	GetClientToken() *string
	SetEventKey(v string) *SubscribeDwsEventRequest
	GetEventKey() *string
	SetFilterConditions(v []*SubscribeDwsEventRequestFilterConditions) *SubscribeDwsEventRequest
	GetFilterConditions() []*SubscribeDwsEventRequestFilterConditions
	SetUserId(v string) *SubscribeDwsEventRequest
	GetUserId() *string
}

type SubscribeDwsEventRequest struct {
	// example:
	//
	// biz-req-20261222-0001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// user_im_message_receive_group
	EventKey         *string                                     `json:"eventKey,omitempty" xml:"eventKey,omitempty"`
	FilterConditions []*SubscribeDwsEventRequestFilterConditions `json:"filterConditions,omitempty" xml:"filterConditions,omitempty" type:"Repeated"`
	// This parameter is required.
	//
	// example:
	//
	// 375509
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s SubscribeDwsEventRequest) String() string {
	return dara.Prettify(s)
}

func (s SubscribeDwsEventRequest) GoString() string {
	return s.String()
}

func (s *SubscribeDwsEventRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SubscribeDwsEventRequest) GetEventKey() *string {
	return s.EventKey
}

func (s *SubscribeDwsEventRequest) GetFilterConditions() []*SubscribeDwsEventRequestFilterConditions {
	return s.FilterConditions
}

func (s *SubscribeDwsEventRequest) GetUserId() *string {
	return s.UserId
}

func (s *SubscribeDwsEventRequest) SetClientToken(v string) *SubscribeDwsEventRequest {
	s.ClientToken = &v
	return s
}

func (s *SubscribeDwsEventRequest) SetEventKey(v string) *SubscribeDwsEventRequest {
	s.EventKey = &v
	return s
}

func (s *SubscribeDwsEventRequest) SetFilterConditions(v []*SubscribeDwsEventRequestFilterConditions) *SubscribeDwsEventRequest {
	s.FilterConditions = v
	return s
}

func (s *SubscribeDwsEventRequest) SetUserId(v string) *SubscribeDwsEventRequest {
	s.UserId = &v
	return s
}

func (s *SubscribeDwsEventRequest) Validate() error {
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

type SubscribeDwsEventRequestFilterConditions struct {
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

func (s SubscribeDwsEventRequestFilterConditions) String() string {
	return dara.Prettify(s)
}

func (s SubscribeDwsEventRequestFilterConditions) GoString() string {
	return s.String()
}

func (s *SubscribeDwsEventRequestFilterConditions) GetCalendarIds() []*string {
	return s.CalendarIds
}

func (s *SubscribeDwsEventRequestFilterConditions) GetChangeTypes() []*string {
	return s.ChangeTypes
}

func (s *SubscribeDwsEventRequestFilterConditions) GetOpenConversationId() *string {
	return s.OpenConversationId
}

func (s *SubscribeDwsEventRequestFilterConditions) GetResourceId() *string {
	return s.ResourceId
}

func (s *SubscribeDwsEventRequestFilterConditions) GetResourceType() *string {
	return s.ResourceType
}

func (s *SubscribeDwsEventRequestFilterConditions) GetRoleTypes() []*string {
	return s.RoleTypes
}

func (s *SubscribeDwsEventRequestFilterConditions) GetTargetUserId() *string {
	return s.TargetUserId
}

func (s *SubscribeDwsEventRequestFilterConditions) SetCalendarIds(v []*string) *SubscribeDwsEventRequestFilterConditions {
	s.CalendarIds = v
	return s
}

func (s *SubscribeDwsEventRequestFilterConditions) SetChangeTypes(v []*string) *SubscribeDwsEventRequestFilterConditions {
	s.ChangeTypes = v
	return s
}

func (s *SubscribeDwsEventRequestFilterConditions) SetOpenConversationId(v string) *SubscribeDwsEventRequestFilterConditions {
	s.OpenConversationId = &v
	return s
}

func (s *SubscribeDwsEventRequestFilterConditions) SetResourceId(v string) *SubscribeDwsEventRequestFilterConditions {
	s.ResourceId = &v
	return s
}

func (s *SubscribeDwsEventRequestFilterConditions) SetResourceType(v string) *SubscribeDwsEventRequestFilterConditions {
	s.ResourceType = &v
	return s
}

func (s *SubscribeDwsEventRequestFilterConditions) SetRoleTypes(v []*string) *SubscribeDwsEventRequestFilterConditions {
	s.RoleTypes = v
	return s
}

func (s *SubscribeDwsEventRequestFilterConditions) SetTargetUserId(v string) *SubscribeDwsEventRequestFilterConditions {
	s.TargetUserId = &v
	return s
}

func (s *SubscribeDwsEventRequestFilterConditions) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDwsEventSubscriptionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCursorId(v int64) *ListDwsEventSubscriptionsRequest
	GetCursorId() *int64
	SetEventKey(v string) *ListDwsEventSubscriptionsRequest
	GetEventKey() *string
	SetIncludeItems(v bool) *ListDwsEventSubscriptionsRequest
	GetIncludeItems() *bool
	SetLimit(v int32) *ListDwsEventSubscriptionsRequest
	GetLimit() *int32
	SetState(v string) *ListDwsEventSubscriptionsRequest
	GetState() *string
	SetUserId(v string) *ListDwsEventSubscriptionsRequest
	GetUserId() *string
}

type ListDwsEventSubscriptionsRequest struct {
	// example:
	//
	// 0
	CursorId *int64 `json:"cursorId,omitempty" xml:"cursorId,omitempty"`
	// example:
	//
	// user_im_message_receive_group
	EventKey *string `json:"eventKey,omitempty" xml:"eventKey,omitempty"`
	// example:
	//
	// true
	IncludeItems *bool `json:"includeItems,omitempty" xml:"includeItems,omitempty"`
	// example:
	//
	// 20
	Limit *int32 `json:"limit,omitempty" xml:"limit,omitempty"`
	// example:
	//
	// ACTIVE
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// example:
	//
	// 375509
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s ListDwsEventSubscriptionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDwsEventSubscriptionsRequest) GoString() string {
	return s.String()
}

func (s *ListDwsEventSubscriptionsRequest) GetCursorId() *int64 {
	return s.CursorId
}

func (s *ListDwsEventSubscriptionsRequest) GetEventKey() *string {
	return s.EventKey
}

func (s *ListDwsEventSubscriptionsRequest) GetIncludeItems() *bool {
	return s.IncludeItems
}

func (s *ListDwsEventSubscriptionsRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *ListDwsEventSubscriptionsRequest) GetState() *string {
	return s.State
}

func (s *ListDwsEventSubscriptionsRequest) GetUserId() *string {
	return s.UserId
}

func (s *ListDwsEventSubscriptionsRequest) SetCursorId(v int64) *ListDwsEventSubscriptionsRequest {
	s.CursorId = &v
	return s
}

func (s *ListDwsEventSubscriptionsRequest) SetEventKey(v string) *ListDwsEventSubscriptionsRequest {
	s.EventKey = &v
	return s
}

func (s *ListDwsEventSubscriptionsRequest) SetIncludeItems(v bool) *ListDwsEventSubscriptionsRequest {
	s.IncludeItems = &v
	return s
}

func (s *ListDwsEventSubscriptionsRequest) SetLimit(v int32) *ListDwsEventSubscriptionsRequest {
	s.Limit = &v
	return s
}

func (s *ListDwsEventSubscriptionsRequest) SetState(v string) *ListDwsEventSubscriptionsRequest {
	s.State = &v
	return s
}

func (s *ListDwsEventSubscriptionsRequest) SetUserId(v string) *ListDwsEventSubscriptionsRequest {
	s.UserId = &v
	return s
}

func (s *ListDwsEventSubscriptionsRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListBindAccountLessLoginUserRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientType(v int32) *ListBindAccountLessLoginUserRequest
	GetClientType() *int32
	SetEndUserIds(v []*string) *ListBindAccountLessLoginUserRequest
	GetEndUserIds() []*string
	SetMainBizType(v string) *ListBindAccountLessLoginUserRequest
	GetMainBizType() *string
}

type ListBindAccountLessLoginUserRequest struct {
	// The terminal type. Valid values: 1: Zero client. 2: Soft client.
	//
	// example:
	//
	// 1
	ClientType *int32 `json:"ClientType,omitempty" xml:"ClientType,omitempty"`
	// The list of user logon identifiers.
	EndUserIds []*string `json:"EndUserIds,omitempty" xml:"EndUserIds,omitempty" type:"Repeated"`
	// The main business type.
	//
	// example:
	//
	// enterprise
	MainBizType *string `json:"MainBizType,omitempty" xml:"MainBizType,omitempty"`
}

func (s ListBindAccountLessLoginUserRequest) String() string {
	return dara.Prettify(s)
}

func (s ListBindAccountLessLoginUserRequest) GoString() string {
	return s.String()
}

func (s *ListBindAccountLessLoginUserRequest) GetClientType() *int32 {
	return s.ClientType
}

func (s *ListBindAccountLessLoginUserRequest) GetEndUserIds() []*string {
	return s.EndUserIds
}

func (s *ListBindAccountLessLoginUserRequest) GetMainBizType() *string {
	return s.MainBizType
}

func (s *ListBindAccountLessLoginUserRequest) SetClientType(v int32) *ListBindAccountLessLoginUserRequest {
	s.ClientType = &v
	return s
}

func (s *ListBindAccountLessLoginUserRequest) SetEndUserIds(v []*string) *ListBindAccountLessLoginUserRequest {
	s.EndUserIds = v
	return s
}

func (s *ListBindAccountLessLoginUserRequest) SetMainBizType(v string) *ListBindAccountLessLoginUserRequest {
	s.MainBizType = &v
	return s
}

func (s *ListBindAccountLessLoginUserRequest) Validate() error {
	return dara.Validate(s)
}

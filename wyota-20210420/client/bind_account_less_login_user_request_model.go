// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBindAccountLessLoginUserRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndUserId(v string) *BindAccountLessLoginUserRequest
	GetEndUserId() *string
	SetSerialNumber(v string) *BindAccountLessLoginUserRequest
	GetSerialNumber() *string
	SetUuid(v string) *BindAccountLessLoginUserRequest
	GetUuid() *string
}

type BindAccountLessLoginUserRequest struct {
	// The ID of the user to be bound.
	//
	// example:
	//
	// user-001
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// The serial number of the hardware terminal to which the passwordless logon user is to be bound.
	//
	// example:
	//
	// ODN49YQCPQYC****
	SerialNumber *string `json:"SerialNumber,omitempty" xml:"SerialNumber,omitempty"`
	// The unique identifier of the terminal to which the passwordless logon user is to be bound.
	//
	// example:
	//
	// 04873D3898B51A7DF2455C1E1DC9****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s BindAccountLessLoginUserRequest) String() string {
	return dara.Prettify(s)
}

func (s BindAccountLessLoginUserRequest) GoString() string {
	return s.String()
}

func (s *BindAccountLessLoginUserRequest) GetEndUserId() *string {
	return s.EndUserId
}

func (s *BindAccountLessLoginUserRequest) GetSerialNumber() *string {
	return s.SerialNumber
}

func (s *BindAccountLessLoginUserRequest) GetUuid() *string {
	return s.Uuid
}

func (s *BindAccountLessLoginUserRequest) SetEndUserId(v string) *BindAccountLessLoginUserRequest {
	s.EndUserId = &v
	return s
}

func (s *BindAccountLessLoginUserRequest) SetSerialNumber(v string) *BindAccountLessLoginUserRequest {
	s.SerialNumber = &v
	return s
}

func (s *BindAccountLessLoginUserRequest) SetUuid(v string) *BindAccountLessLoginUserRequest {
	s.Uuid = &v
	return s
}

func (s *BindAccountLessLoginUserRequest) Validate() error {
	return dara.Validate(s)
}

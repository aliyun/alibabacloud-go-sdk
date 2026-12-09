// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateInstanceAccountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPassword(v string) *CreateInstanceAccountRequest
	GetPassword() *string
	SetRemark(v string) *CreateInstanceAccountRequest
	GetRemark() *string
	SetUsername(v string) *CreateInstanceAccountRequest
	GetUsername() *string
}

type CreateInstanceAccountRequest struct {
	// The account password.
	//
	// This parameter is required.
	//
	// example:
	//
	// Demo@123456
	Password *string `json:"password,omitempty" xml:"password,omitempty"`
	// The remark.
	//
	// example:
	//
	// This is the remark for test.
	Remark *string `json:"remark,omitempty" xml:"remark,omitempty"`
	// The account name.
	//
	// This parameter is required.
	//
	// example:
	//
	// demouser
	Username *string `json:"username,omitempty" xml:"username,omitempty"`
}

func (s CreateInstanceAccountRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateInstanceAccountRequest) GoString() string {
	return s.String()
}

func (s *CreateInstanceAccountRequest) GetPassword() *string {
	return s.Password
}

func (s *CreateInstanceAccountRequest) GetRemark() *string {
	return s.Remark
}

func (s *CreateInstanceAccountRequest) GetUsername() *string {
	return s.Username
}

func (s *CreateInstanceAccountRequest) SetPassword(v string) *CreateInstanceAccountRequest {
	s.Password = &v
	return s
}

func (s *CreateInstanceAccountRequest) SetRemark(v string) *CreateInstanceAccountRequest {
	s.Remark = &v
	return s
}

func (s *CreateInstanceAccountRequest) SetUsername(v string) *CreateInstanceAccountRequest {
	s.Username = &v
	return s
}

func (s *CreateInstanceAccountRequest) Validate() error {
	return dara.Validate(s)
}

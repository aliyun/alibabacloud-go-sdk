// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyUserBasicInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *ModifyUserBasicInfoRequest
	GetBusinessChannel() *string
	SetEmail(v string) *ModifyUserBasicInfoRequest
	GetEmail() *string
	SetEndUserId(v string) *ModifyUserBasicInfoRequest
	GetEndUserId() *string
	SetPhone(v string) *ModifyUserBasicInfoRequest
	GetPhone() *string
	SetRealNickName(v string) *ModifyUserBasicInfoRequest
	GetRealNickName() *string
	SetRemark(v string) *ModifyUserBasicInfoRequest
	GetRemark() *string
}

type ModifyUserBasicInfoRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The email address of the convenience account.
	//
	// example:
	//
	// username@example.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The username of the convenience account.
	//
	// This parameter is required.
	//
	// example:
	//
	// alice
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// The phone number of the convenience account.
	//
	// example:
	//
	// 1381111****
	Phone *string `json:"Phone,omitempty" xml:"Phone,omitempty"`
	// The actual nickname of the convenience account.
	//
	// example:
	//
	// John Doe
	RealNickName *string `json:"RealNickName,omitempty" xml:"RealNickName,omitempty"`
	// The remarks for the convenience account.
	//
	// example:
	//
	// R&D department account
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
}

func (s ModifyUserBasicInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyUserBasicInfoRequest) GoString() string {
	return s.String()
}

func (s *ModifyUserBasicInfoRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *ModifyUserBasicInfoRequest) GetEmail() *string {
	return s.Email
}

func (s *ModifyUserBasicInfoRequest) GetEndUserId() *string {
	return s.EndUserId
}

func (s *ModifyUserBasicInfoRequest) GetPhone() *string {
	return s.Phone
}

func (s *ModifyUserBasicInfoRequest) GetRealNickName() *string {
	return s.RealNickName
}

func (s *ModifyUserBasicInfoRequest) GetRemark() *string {
	return s.Remark
}

func (s *ModifyUserBasicInfoRequest) SetBusinessChannel(v string) *ModifyUserBasicInfoRequest {
	s.BusinessChannel = &v
	return s
}

func (s *ModifyUserBasicInfoRequest) SetEmail(v string) *ModifyUserBasicInfoRequest {
	s.Email = &v
	return s
}

func (s *ModifyUserBasicInfoRequest) SetEndUserId(v string) *ModifyUserBasicInfoRequest {
	s.EndUserId = &v
	return s
}

func (s *ModifyUserBasicInfoRequest) SetPhone(v string) *ModifyUserBasicInfoRequest {
	s.Phone = &v
	return s
}

func (s *ModifyUserBasicInfoRequest) SetRealNickName(v string) *ModifyUserBasicInfoRequest {
	s.RealNickName = &v
	return s
}

func (s *ModifyUserBasicInfoRequest) SetRemark(v string) *ModifyUserBasicInfoRequest {
	s.Remark = &v
	return s
}

func (s *ModifyUserBasicInfoRequest) Validate() error {
	return dara.Validate(s)
}

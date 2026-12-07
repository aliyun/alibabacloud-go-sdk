// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUsersBasicInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeUsersBasicInfoResponseBody
	GetRequestId() *string
	SetUsers(v []*DescribeUsersBasicInfoResponseBodyUsers) *DescribeUsersBasicInfoResponseBody
	GetUsers() []*DescribeUsersBasicInfoResponseBodyUsers
}

type DescribeUsersBasicInfoResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of basic user information.
	Users []*DescribeUsersBasicInfoResponseBodyUsers `json:"Users,omitempty" xml:"Users,omitempty" type:"Repeated"`
}

func (s DescribeUsersBasicInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeUsersBasicInfoResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeUsersBasicInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeUsersBasicInfoResponseBody) GetUsers() []*DescribeUsersBasicInfoResponseBodyUsers {
	return s.Users
}

func (s *DescribeUsersBasicInfoResponseBody) SetRequestId(v string) *DescribeUsersBasicInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeUsersBasicInfoResponseBody) SetUsers(v []*DescribeUsersBasicInfoResponseBodyUsers) *DescribeUsersBasicInfoResponseBody {
	s.Users = v
	return s
}

func (s *DescribeUsersBasicInfoResponseBody) Validate() error {
	if s.Users != nil {
		for _, item := range s.Users {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeUsersBasicInfoResponseBodyUsers struct {
	// The email address of the user.
	//
	// example:
	//
	// username@example.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The username.
	//
	// example:
	//
	// alice
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// The nickname of the user.
	//
	// example:
	//
	// Zhang San
	NickName *string `json:"NickName,omitempty" xml:"NickName,omitempty"`
	// The mobile phone number of the user.
	//
	// example:
	//
	// 1381111****
	Phone *string `json:"Phone,omitempty" xml:"Phone,omitempty"`
	// The status of the user.
	//
	// example:
	//
	// 0
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The globally unique ID of the account in Wuying.
	//
	// example:
	//
	// 41fd1254d8f7****
	WyId *string `json:"WyId,omitempty" xml:"WyId,omitempty"`
}

func (s DescribeUsersBasicInfoResponseBodyUsers) String() string {
	return dara.Prettify(s)
}

func (s DescribeUsersBasicInfoResponseBodyUsers) GoString() string {
	return s.String()
}

func (s *DescribeUsersBasicInfoResponseBodyUsers) GetEmail() *string {
	return s.Email
}

func (s *DescribeUsersBasicInfoResponseBodyUsers) GetEndUserId() *string {
	return s.EndUserId
}

func (s *DescribeUsersBasicInfoResponseBodyUsers) GetNickName() *string {
	return s.NickName
}

func (s *DescribeUsersBasicInfoResponseBodyUsers) GetPhone() *string {
	return s.Phone
}

func (s *DescribeUsersBasicInfoResponseBodyUsers) GetStatus() *int32 {
	return s.Status
}

func (s *DescribeUsersBasicInfoResponseBodyUsers) GetWyId() *string {
	return s.WyId
}

func (s *DescribeUsersBasicInfoResponseBodyUsers) SetEmail(v string) *DescribeUsersBasicInfoResponseBodyUsers {
	s.Email = &v
	return s
}

func (s *DescribeUsersBasicInfoResponseBodyUsers) SetEndUserId(v string) *DescribeUsersBasicInfoResponseBodyUsers {
	s.EndUserId = &v
	return s
}

func (s *DescribeUsersBasicInfoResponseBodyUsers) SetNickName(v string) *DescribeUsersBasicInfoResponseBodyUsers {
	s.NickName = &v
	return s
}

func (s *DescribeUsersBasicInfoResponseBodyUsers) SetPhone(v string) *DescribeUsersBasicInfoResponseBodyUsers {
	s.Phone = &v
	return s
}

func (s *DescribeUsersBasicInfoResponseBodyUsers) SetStatus(v int32) *DescribeUsersBasicInfoResponseBodyUsers {
	s.Status = &v
	return s
}

func (s *DescribeUsersBasicInfoResponseBodyUsers) SetWyId(v string) *DescribeUsersBasicInfoResponseBodyUsers {
	s.WyId = &v
	return s
}

func (s *DescribeUsersBasicInfoResponseBodyUsers) Validate() error {
	return dara.Validate(s)
}

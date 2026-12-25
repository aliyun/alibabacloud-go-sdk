// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewaySMBUsersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetActiveDirectory(v bool) *DescribeGatewaySMBUsersResponseBody
	GetActiveDirectory() *bool
	SetCode(v string) *DescribeGatewaySMBUsersResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeGatewaySMBUsersResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeGatewaySMBUsersResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeGatewaySMBUsersResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeGatewaySMBUsersResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewaySMBUsersResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DescribeGatewaySMBUsersResponseBody
	GetTotalCount() *int32
	SetUsers(v *DescribeGatewaySMBUsersResponseBodyUsers) *DescribeGatewaySMBUsersResponseBody
	GetUsers() *DescribeGatewaySMBUsersResponseBodyUsers
}

type DescribeGatewaySMBUsersResponseBody struct {
	// Indicates whether the gateway is added to a Windows Active Directory (AD) domain.
	//
	// - false (default): The gateway is not added.
	//
	// - true: The gateway is added.
	//
	// example:
	//
	// false
	ActiveDirectory *bool `json:"ActiveDirectory,omitempty" xml:"ActiveDirectory,omitempty"`
	// The status code. A status code of 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 4C02F482-FC2E-45BF-88C5-8D40134D11**
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of SMB usernames.
	//
	// example:
	//
	// 1
	TotalCount *int32                                    `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	Users      *DescribeGatewaySMBUsersResponseBodyUsers `json:"Users,omitempty" xml:"Users,omitempty" type:"Struct"`
}

func (s DescribeGatewaySMBUsersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaySMBUsersResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewaySMBUsersResponseBody) GetActiveDirectory() *bool {
	return s.ActiveDirectory
}

func (s *DescribeGatewaySMBUsersResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewaySMBUsersResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewaySMBUsersResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeGatewaySMBUsersResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeGatewaySMBUsersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewaySMBUsersResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewaySMBUsersResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeGatewaySMBUsersResponseBody) GetUsers() *DescribeGatewaySMBUsersResponseBodyUsers {
	return s.Users
}

func (s *DescribeGatewaySMBUsersResponseBody) SetActiveDirectory(v bool) *DescribeGatewaySMBUsersResponseBody {
	s.ActiveDirectory = &v
	return s
}

func (s *DescribeGatewaySMBUsersResponseBody) SetCode(v string) *DescribeGatewaySMBUsersResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewaySMBUsersResponseBody) SetMessage(v string) *DescribeGatewaySMBUsersResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewaySMBUsersResponseBody) SetPageNumber(v int32) *DescribeGatewaySMBUsersResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeGatewaySMBUsersResponseBody) SetPageSize(v int32) *DescribeGatewaySMBUsersResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeGatewaySMBUsersResponseBody) SetRequestId(v string) *DescribeGatewaySMBUsersResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewaySMBUsersResponseBody) SetSuccess(v bool) *DescribeGatewaySMBUsersResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewaySMBUsersResponseBody) SetTotalCount(v int32) *DescribeGatewaySMBUsersResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeGatewaySMBUsersResponseBody) SetUsers(v *DescribeGatewaySMBUsersResponseBodyUsers) *DescribeGatewaySMBUsersResponseBody {
	s.Users = v
	return s
}

func (s *DescribeGatewaySMBUsersResponseBody) Validate() error {
	if s.Users != nil {
		if err := s.Users.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeGatewaySMBUsersResponseBodyUsers struct {
	User []*DescribeGatewaySMBUsersResponseBodyUsersUser `json:"User,omitempty" xml:"User,omitempty" type:"Repeated"`
}

func (s DescribeGatewaySMBUsersResponseBodyUsers) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaySMBUsersResponseBodyUsers) GoString() string {
	return s.String()
}

func (s *DescribeGatewaySMBUsersResponseBodyUsers) GetUser() []*DescribeGatewaySMBUsersResponseBodyUsersUser {
	return s.User
}

func (s *DescribeGatewaySMBUsersResponseBodyUsers) SetUser(v []*DescribeGatewaySMBUsersResponseBodyUsersUser) *DescribeGatewaySMBUsersResponseBodyUsers {
	s.User = v
	return s
}

func (s *DescribeGatewaySMBUsersResponseBodyUsers) Validate() error {
	if s.User != nil {
		for _, item := range s.User {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeGatewaySMBUsersResponseBodyUsersUser struct {
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
}

func (s DescribeGatewaySMBUsersResponseBodyUsersUser) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaySMBUsersResponseBodyUsersUser) GoString() string {
	return s.String()
}

func (s *DescribeGatewaySMBUsersResponseBodyUsersUser) GetUsername() *string {
	return s.Username
}

func (s *DescribeGatewaySMBUsersResponseBodyUsersUser) SetUsername(v string) *DescribeGatewaySMBUsersResponseBodyUsersUser {
	s.Username = &v
	return s
}

func (s *DescribeGatewaySMBUsersResponseBodyUsersUser) Validate() error {
	return dara.Validate(s)
}

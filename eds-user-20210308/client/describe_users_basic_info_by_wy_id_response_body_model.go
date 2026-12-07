// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUsersBasicInfoByWyIdResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeUsersBasicInfoByWyIdResponseBody
	GetRequestId() *string
	SetUsersBasicInfo(v []*DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) *DescribeUsersBasicInfoByWyIdResponseBody
	GetUsersBasicInfo() []*DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo
}

type DescribeUsersBasicInfoByWyIdResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of basic user information.
	UsersBasicInfo []*DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo `json:"UsersBasicInfo,omitempty" xml:"UsersBasicInfo,omitempty" type:"Repeated"`
}

func (s DescribeUsersBasicInfoByWyIdResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeUsersBasicInfoByWyIdResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeUsersBasicInfoByWyIdResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeUsersBasicInfoByWyIdResponseBody) GetUsersBasicInfo() []*DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo {
	return s.UsersBasicInfo
}

func (s *DescribeUsersBasicInfoByWyIdResponseBody) SetRequestId(v string) *DescribeUsersBasicInfoByWyIdResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeUsersBasicInfoByWyIdResponseBody) SetUsersBasicInfo(v []*DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) *DescribeUsersBasicInfoByWyIdResponseBody {
	s.UsersBasicInfo = v
	return s
}

func (s *DescribeUsersBasicInfoByWyIdResponseBody) Validate() error {
	if s.UsersBasicInfo != nil {
		for _, item := range s.UsersBasicInfo {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo struct {
	// The account type of the user.
	//
	// example:
	//
	// Simple
	AccountType *string `json:"AccountType,omitempty" xml:"AccountType,omitempty"`
	// The Alibaba Cloud account ID to which the account belongs.
	//
	// example:
	//
	// 176839936483****
	AliUid *int64 `json:"AliUid,omitempty" xml:"AliUid,omitempty"`
	// The domain name.
	//
	// example:
	//
	// ad.example.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The username of the Wuying account.
	//
	// example:
	//
	// alice
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// The globally unique ID of the Wuying account.
	//
	// example:
	//
	// 41fd1254d8f7****
	WyId *string `json:"WyId,omitempty" xml:"WyId,omitempty"`
}

func (s DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) GoString() string {
	return s.String()
}

func (s *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) GetAccountType() *string {
	return s.AccountType
}

func (s *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) GetAliUid() *int64 {
	return s.AliUid
}

func (s *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) GetDomainName() *string {
	return s.DomainName
}

func (s *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) GetEndUserId() *string {
	return s.EndUserId
}

func (s *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) GetWyId() *string {
	return s.WyId
}

func (s *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) SetAccountType(v string) *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo {
	s.AccountType = &v
	return s
}

func (s *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) SetAliUid(v int64) *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo {
	s.AliUid = &v
	return s
}

func (s *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) SetDomainName(v string) *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo {
	s.DomainName = &v
	return s
}

func (s *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) SetEndUserId(v string) *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo {
	s.EndUserId = &v
	return s
}

func (s *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) SetWyId(v string) *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo {
	s.WyId = &v
	return s
}

func (s *DescribeUsersBasicInfoByWyIdResponseBodyUsersBasicInfo) Validate() error {
	return dara.Validate(s)
}

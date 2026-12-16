// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetUserCreditLimitRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCreditLimit(v float64) *SetUserCreditLimitRequest
	GetCreditLimit() *float64
	SetUserGroupIds(v string) *SetUserCreditLimitRequest
	GetUserGroupIds() *string
	SetUserIds(v string) *SetUserCreditLimitRequest
	GetUserIds() *string
}

type SetUserCreditLimitRequest struct {
	// The individual credit limit. Valid values:
	//
	// - Not specified: No limit is set for the individual.
	//
	// - 0: The account is locked.
	//
	// - Greater than 0: A specific limit that does not exceed the total quota of the organization. Negative values are invalid.
	//
	// example:
	//
	// 100
	CreditLimit *float64 `json:"CreditLimit,omitempty" xml:"CreditLimit,omitempty"`
	// The list of target user group IDs, separated by commas. Members of child user groups are recursively included.
	//
	// example:
	//
	// asdasa
	UserGroupIds *string `json:"UserGroupIds,omitempty" xml:"UserGroupIds,omitempty"`
	// The list of target user IDs, separated by commas. You must specify at least one of UserIds and UserGroupIds. If both are specified, the union of the two is used.
	//
	// example:
	//
	// sasdasda
	UserIds *string `json:"UserIds,omitempty" xml:"UserIds,omitempty"`
}

func (s SetUserCreditLimitRequest) String() string {
	return dara.Prettify(s)
}

func (s SetUserCreditLimitRequest) GoString() string {
	return s.String()
}

func (s *SetUserCreditLimitRequest) GetCreditLimit() *float64 {
	return s.CreditLimit
}

func (s *SetUserCreditLimitRequest) GetUserGroupIds() *string {
	return s.UserGroupIds
}

func (s *SetUserCreditLimitRequest) GetUserIds() *string {
	return s.UserIds
}

func (s *SetUserCreditLimitRequest) SetCreditLimit(v float64) *SetUserCreditLimitRequest {
	s.CreditLimit = &v
	return s
}

func (s *SetUserCreditLimitRequest) SetUserGroupIds(v string) *SetUserCreditLimitRequest {
	s.UserGroupIds = &v
	return s
}

func (s *SetUserCreditLimitRequest) SetUserIds(v string) *SetUserCreditLimitRequest {
	s.UserIds = &v
	return s
}

func (s *SetUserCreditLimitRequest) Validate() error {
	return dara.Validate(s)
}

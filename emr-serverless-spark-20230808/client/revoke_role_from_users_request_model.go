// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRevokeRoleFromUsersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRoleArn(v string) *RevokeRoleFromUsersRequest
	GetRoleArn() *string
	SetUserArns(v []*string) *RevokeRoleFromUsersRequest
	GetUserArns() []*string
	SetRegionId(v string) *RevokeRoleFromUsersRequest
	GetRegionId() *string
}

type RevokeRoleFromUsersRequest struct {
	// The ARN of the role.
	//
	// example:
	//
	// acs:emr::w-7e0fdfd197728bfe:role/Owner
	RoleArn *string `json:"roleArn,omitempty" xml:"roleArn,omitempty"`
	// The list of user ARNs.
	//
	// example:
	//
	// ["acs:emr::w-7e0fdfd197728bfe:member/300890999414063773","acs:emr::w-7e0fdfd197728bfe:member/200447151544399331"]
	UserArns []*string `json:"userArns,omitempty" xml:"userArns,omitempty" type:"Repeated"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
}

func (s RevokeRoleFromUsersRequest) String() string {
	return dara.Prettify(s)
}

func (s RevokeRoleFromUsersRequest) GoString() string {
	return s.String()
}

func (s *RevokeRoleFromUsersRequest) GetRoleArn() *string {
	return s.RoleArn
}

func (s *RevokeRoleFromUsersRequest) GetUserArns() []*string {
	return s.UserArns
}

func (s *RevokeRoleFromUsersRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *RevokeRoleFromUsersRequest) SetRoleArn(v string) *RevokeRoleFromUsersRequest {
	s.RoleArn = &v
	return s
}

func (s *RevokeRoleFromUsersRequest) SetUserArns(v []*string) *RevokeRoleFromUsersRequest {
	s.UserArns = v
	return s
}

func (s *RevokeRoleFromUsersRequest) SetRegionId(v string) *RevokeRoleFromUsersRequest {
	s.RegionId = &v
	return s
}

func (s *RevokeRoleFromUsersRequest) Validate() error {
	return dara.Validate(s)
}

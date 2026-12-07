// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveMemberRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMemberArn(v string) *RemoveMemberRequest
	GetMemberArn() *string
	SetRegionId(v string) *RemoveMemberRequest
	GetRegionId() *string
}

type RemoveMemberRequest struct {
	// The ARN of the user.
	//
	// This parameter is required.
	//
	// example:
	//
	// acs:emr::w-7e0fdfd197728bfe:member/300890999414063773
	MemberArn *string `json:"memberArn,omitempty" xml:"memberArn,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
}

func (s RemoveMemberRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveMemberRequest) GoString() string {
	return s.String()
}

func (s *RemoveMemberRequest) GetMemberArn() *string {
	return s.MemberArn
}

func (s *RemoveMemberRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *RemoveMemberRequest) SetMemberArn(v string) *RemoveMemberRequest {
	s.MemberArn = &v
	return s
}

func (s *RemoveMemberRequest) SetRegionId(v string) *RemoveMemberRequest {
	s.RegionId = &v
	return s
}

func (s *RemoveMemberRequest) Validate() error {
	return dara.Validate(s)
}

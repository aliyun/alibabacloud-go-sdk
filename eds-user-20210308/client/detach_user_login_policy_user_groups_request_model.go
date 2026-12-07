// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDetachUserLoginPolicyUserGroupsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *DetachUserLoginPolicyUserGroupsRequest
	GetBusinessChannel() *string
	SetUserGroupIds(v []*string) *DetachUserLoginPolicyUserGroupsRequest
	GetUserGroupIds() []*string
}

type DetachUserLoginPolicyUserGroupsRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The list of user group IDs to dissociate.
	UserGroupIds []*string `json:"UserGroupIds,omitempty" xml:"UserGroupIds,omitempty" type:"Repeated"`
}

func (s DetachUserLoginPolicyUserGroupsRequest) String() string {
	return dara.Prettify(s)
}

func (s DetachUserLoginPolicyUserGroupsRequest) GoString() string {
	return s.String()
}

func (s *DetachUserLoginPolicyUserGroupsRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *DetachUserLoginPolicyUserGroupsRequest) GetUserGroupIds() []*string {
	return s.UserGroupIds
}

func (s *DetachUserLoginPolicyUserGroupsRequest) SetBusinessChannel(v string) *DetachUserLoginPolicyUserGroupsRequest {
	s.BusinessChannel = &v
	return s
}

func (s *DetachUserLoginPolicyUserGroupsRequest) SetUserGroupIds(v []*string) *DetachUserLoginPolicyUserGroupsRequest {
	s.UserGroupIds = v
	return s
}

func (s *DetachUserLoginPolicyUserGroupsRequest) Validate() error {
	return dara.Validate(s)
}

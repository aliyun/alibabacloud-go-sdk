// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAttachUserLoginPolicyUserGroupsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *AttachUserLoginPolicyUserGroupsRequest
	GetBusinessChannel() *string
	SetPolicyId(v string) *AttachUserLoginPolicyUserGroupsRequest
	GetPolicyId() *string
	SetUserGroupIds(v []*string) *AttachUserLoginPolicyUserGroupsRequest
	GetUserGroupIds() []*string
}

type AttachUserLoginPolicyUserGroupsRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The ID of the logon policy to which you want to associate the user groups.
	//
	// example:
	//
	// up-89unlabdl****
	PolicyId *string `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The list of user group IDs to associate.
	UserGroupIds []*string `json:"UserGroupIds,omitempty" xml:"UserGroupIds,omitempty" type:"Repeated"`
}

func (s AttachUserLoginPolicyUserGroupsRequest) String() string {
	return dara.Prettify(s)
}

func (s AttachUserLoginPolicyUserGroupsRequest) GoString() string {
	return s.String()
}

func (s *AttachUserLoginPolicyUserGroupsRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *AttachUserLoginPolicyUserGroupsRequest) GetPolicyId() *string {
	return s.PolicyId
}

func (s *AttachUserLoginPolicyUserGroupsRequest) GetUserGroupIds() []*string {
	return s.UserGroupIds
}

func (s *AttachUserLoginPolicyUserGroupsRequest) SetBusinessChannel(v string) *AttachUserLoginPolicyUserGroupsRequest {
	s.BusinessChannel = &v
	return s
}

func (s *AttachUserLoginPolicyUserGroupsRequest) SetPolicyId(v string) *AttachUserLoginPolicyUserGroupsRequest {
	s.PolicyId = &v
	return s
}

func (s *AttachUserLoginPolicyUserGroupsRequest) SetUserGroupIds(v []*string) *AttachUserLoginPolicyUserGroupsRequest {
	s.UserGroupIds = v
	return s
}

func (s *AttachUserLoginPolicyUserGroupsRequest) Validate() error {
	return dara.Validate(s)
}

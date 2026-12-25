// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloneStandardGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CloneStandardGroupRequest
	GetDescription() *string
	SetGroupName(v string) *CloneStandardGroupRequest
	GetGroupName() *string
	SetSourceGroupId(v string) *CloneStandardGroupRequest
	GetSourceGroupId() *string
}

type CloneStandardGroupRequest struct {
	// The description of the destination security rule set.
	//
	// This parameter is required.
	//
	// example:
	//
	// Group for instances in finance production environment
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the destination security rule set.
	//
	// This parameter is required.
	//
	// example:
	//
	// finance-production
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
	// The ID of the source security rule set.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	SourceGroupId *string `json:"SourceGroupId,omitempty" xml:"SourceGroupId,omitempty"`
}

func (s CloneStandardGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s CloneStandardGroupRequest) GoString() string {
	return s.String()
}

func (s *CloneStandardGroupRequest) GetDescription() *string {
	return s.Description
}

func (s *CloneStandardGroupRequest) GetGroupName() *string {
	return s.GroupName
}

func (s *CloneStandardGroupRequest) GetSourceGroupId() *string {
	return s.SourceGroupId
}

func (s *CloneStandardGroupRequest) SetDescription(v string) *CloneStandardGroupRequest {
	s.Description = &v
	return s
}

func (s *CloneStandardGroupRequest) SetGroupName(v string) *CloneStandardGroupRequest {
	s.GroupName = &v
	return s
}

func (s *CloneStandardGroupRequest) SetSourceGroupId(v string) *CloneStandardGroupRequest {
	s.SourceGroupId = &v
	return s
}

func (s *CloneStandardGroupRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMigratePolicyGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPolicyGroupId(v string) *MigratePolicyGroupRequest
	GetPolicyGroupId() *string
	SetRegionId(v string) *MigratePolicyGroupRequest
	GetRegionId() *string
}

type MigratePolicyGroupRequest struct {
	// The policy ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// pg-gx2x1dhsmthe9****
	PolicyGroupId *string `json:"PolicyGroupId,omitempty" xml:"PolicyGroupId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s MigratePolicyGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s MigratePolicyGroupRequest) GoString() string {
	return s.String()
}

func (s *MigratePolicyGroupRequest) GetPolicyGroupId() *string {
	return s.PolicyGroupId
}

func (s *MigratePolicyGroupRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *MigratePolicyGroupRequest) SetPolicyGroupId(v string) *MigratePolicyGroupRequest {
	s.PolicyGroupId = &v
	return s
}

func (s *MigratePolicyGroupRequest) SetRegionId(v string) *MigratePolicyGroupRequest {
	s.RegionId = &v
	return s
}

func (s *MigratePolicyGroupRequest) Validate() error {
	return dara.Validate(s)
}

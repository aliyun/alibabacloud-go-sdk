// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDnsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *ModifyDnsShrinkRequest
	GetClusterId() *string
	SetHostAliasesShrink(v string) *ModifyDnsShrinkRequest
	GetHostAliasesShrink() *string
	SetInstanceId(v string) *ModifyDnsShrinkRequest
	GetInstanceId() *string
	SetRegionId(v string) *ModifyDnsShrinkRequest
	GetRegionId() *string
}

type ModifyDnsShrinkRequest struct {
	// The cluster ID.
	//
	// example:
	//
	// a6f35c0ff7****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The list of mappings between hostnames and IP addresses.
	//
	// This parameter is required.
	HostAliasesShrink *string `json:"HostAliases,omitempty" xml:"HostAliases,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// f-cn-wwo36qj****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region ID of the workspace.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ModifyDnsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDnsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ModifyDnsShrinkRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *ModifyDnsShrinkRequest) GetHostAliasesShrink() *string {
	return s.HostAliasesShrink
}

func (s *ModifyDnsShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyDnsShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyDnsShrinkRequest) SetClusterId(v string) *ModifyDnsShrinkRequest {
	s.ClusterId = &v
	return s
}

func (s *ModifyDnsShrinkRequest) SetHostAliasesShrink(v string) *ModifyDnsShrinkRequest {
	s.HostAliasesShrink = &v
	return s
}

func (s *ModifyDnsShrinkRequest) SetInstanceId(v string) *ModifyDnsShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyDnsShrinkRequest) SetRegionId(v string) *ModifyDnsShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyDnsShrinkRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteProtectionGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupId(v string) *DeleteProtectionGroupRequest
	GetGroupId() *string
	SetSitePairId(v string) *DeleteProtectionGroupRequest
	GetSitePairId() *string
}

type DeleteProtectionGroupRequest struct {
	// The ID of the protection group.
	//
	// This parameter is required.
	//
	// example:
	//
	// pg-0006k0i2oc2uokiikou2
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The ID of the site pair.
	//
	// example:
	//
	// s-0000000000001
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
}

func (s DeleteProtectionGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteProtectionGroupRequest) GoString() string {
	return s.String()
}

func (s *DeleteProtectionGroupRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *DeleteProtectionGroupRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DeleteProtectionGroupRequest) SetGroupId(v string) *DeleteProtectionGroupRequest {
	s.GroupId = &v
	return s
}

func (s *DeleteProtectionGroupRequest) SetSitePairId(v string) *DeleteProtectionGroupRequest {
	s.SitePairId = &v
	return s
}

func (s *DeleteProtectionGroupRequest) Validate() error {
	return dara.Validate(s)
}

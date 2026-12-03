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

func (s *DeleteProtectionGroupRequest) SetGroupId(v string) *DeleteProtectionGroupRequest {
	s.GroupId = &v
	return s
}

func (s *DeleteProtectionGroupRequest) Validate() error {
	return dara.Validate(s)
}

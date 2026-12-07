// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveDesktopGroupConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfigName(v string) *RemoveDesktopGroupConfigRequest
	GetConfigName() *string
	SetDesktopGroupId(v string) *RemoveDesktopGroupConfigRequest
	GetDesktopGroupId() *string
}

type RemoveDesktopGroupConfigRequest struct {
	// The name of the cloud desktop group configuration to remove.
	//
	// example:
	//
	// demo-config
	ConfigName *string `json:"ConfigName,omitempty" xml:"ConfigName,omitempty"`
	// The ID of the cloud desktop group.
	//
	// example:
	//
	// dg-2i8qxpv6t1a03****
	DesktopGroupId *string `json:"DesktopGroupId,omitempty" xml:"DesktopGroupId,omitempty"`
}

func (s RemoveDesktopGroupConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveDesktopGroupConfigRequest) GoString() string {
	return s.String()
}

func (s *RemoveDesktopGroupConfigRequest) GetConfigName() *string {
	return s.ConfigName
}

func (s *RemoveDesktopGroupConfigRequest) GetDesktopGroupId() *string {
	return s.DesktopGroupId
}

func (s *RemoveDesktopGroupConfigRequest) SetConfigName(v string) *RemoveDesktopGroupConfigRequest {
	s.ConfigName = &v
	return s
}

func (s *RemoveDesktopGroupConfigRequest) SetDesktopGroupId(v string) *RemoveDesktopGroupConfigRequest {
	s.DesktopGroupId = &v
	return s
}

func (s *RemoveDesktopGroupConfigRequest) Validate() error {
	return dara.Validate(s)
}

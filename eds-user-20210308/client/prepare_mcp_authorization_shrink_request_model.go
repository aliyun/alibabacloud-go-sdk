// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPrepareMcpAuthorizationShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *PrepareMcpAuthorizationShrinkRequest
	GetBusinessChannel() *string
	SetEndUserId(v string) *PrepareMcpAuthorizationShrinkRequest
	GetEndUserId() *string
	SetExpiration(v int32) *PrepareMcpAuthorizationShrinkRequest
	GetExpiration() *int32
	SetResourceShrink(v string) *PrepareMcpAuthorizationShrinkRequest
	GetResourceShrink() *string
}

type PrepareMcpAuthorizationShrinkRequest struct {
	// The business channel. Valid values: ENTERPRISE and BUSINESS. Default value: ENTERPRISE.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The ID of the end user. If the user does not exist, automatic creation of a convenience account is performed.
	//
	// This parameter is required.
	//
	// example:
	//
	// user01
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// The validity period of the token, in seconds. Default value: 15552000 (180 days). Valid values: 1 to 15552000.
	//
	// example:
	//
	// 15552000
	Expiration *int32 `json:"Expiration,omitempty" xml:"Expiration,omitempty"`
	// The authorized resource. Currently, only a single cloud desktop pool (DESKTOP_GROUP) is supported.
	//
	// This parameter is required.
	ResourceShrink *string `json:"Resource,omitempty" xml:"Resource,omitempty"`
}

func (s PrepareMcpAuthorizationShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s PrepareMcpAuthorizationShrinkRequest) GoString() string {
	return s.String()
}

func (s *PrepareMcpAuthorizationShrinkRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *PrepareMcpAuthorizationShrinkRequest) GetEndUserId() *string {
	return s.EndUserId
}

func (s *PrepareMcpAuthorizationShrinkRequest) GetExpiration() *int32 {
	return s.Expiration
}

func (s *PrepareMcpAuthorizationShrinkRequest) GetResourceShrink() *string {
	return s.ResourceShrink
}

func (s *PrepareMcpAuthorizationShrinkRequest) SetBusinessChannel(v string) *PrepareMcpAuthorizationShrinkRequest {
	s.BusinessChannel = &v
	return s
}

func (s *PrepareMcpAuthorizationShrinkRequest) SetEndUserId(v string) *PrepareMcpAuthorizationShrinkRequest {
	s.EndUserId = &v
	return s
}

func (s *PrepareMcpAuthorizationShrinkRequest) SetExpiration(v int32) *PrepareMcpAuthorizationShrinkRequest {
	s.Expiration = &v
	return s
}

func (s *PrepareMcpAuthorizationShrinkRequest) SetResourceShrink(v string) *PrepareMcpAuthorizationShrinkRequest {
	s.ResourceShrink = &v
	return s
}

func (s *PrepareMcpAuthorizationShrinkRequest) Validate() error {
	return dara.Validate(s)
}

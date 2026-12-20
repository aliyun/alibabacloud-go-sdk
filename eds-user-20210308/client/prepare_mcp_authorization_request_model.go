// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPrepareMcpAuthorizationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *PrepareMcpAuthorizationRequest
	GetBusinessChannel() *string
	SetEndUserId(v string) *PrepareMcpAuthorizationRequest
	GetEndUserId() *string
	SetExpiration(v int32) *PrepareMcpAuthorizationRequest
	GetExpiration() *int32
	SetResource(v *PrepareMcpAuthorizationRequestResource) *PrepareMcpAuthorizationRequest
	GetResource() *PrepareMcpAuthorizationRequestResource
}

type PrepareMcpAuthorizationRequest struct {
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
	Resource *PrepareMcpAuthorizationRequestResource `json:"Resource,omitempty" xml:"Resource,omitempty" type:"Struct"`
}

func (s PrepareMcpAuthorizationRequest) String() string {
	return dara.Prettify(s)
}

func (s PrepareMcpAuthorizationRequest) GoString() string {
	return s.String()
}

func (s *PrepareMcpAuthorizationRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *PrepareMcpAuthorizationRequest) GetEndUserId() *string {
	return s.EndUserId
}

func (s *PrepareMcpAuthorizationRequest) GetExpiration() *int32 {
	return s.Expiration
}

func (s *PrepareMcpAuthorizationRequest) GetResource() *PrepareMcpAuthorizationRequestResource {
	return s.Resource
}

func (s *PrepareMcpAuthorizationRequest) SetBusinessChannel(v string) *PrepareMcpAuthorizationRequest {
	s.BusinessChannel = &v
	return s
}

func (s *PrepareMcpAuthorizationRequest) SetEndUserId(v string) *PrepareMcpAuthorizationRequest {
	s.EndUserId = &v
	return s
}

func (s *PrepareMcpAuthorizationRequest) SetExpiration(v int32) *PrepareMcpAuthorizationRequest {
	s.Expiration = &v
	return s
}

func (s *PrepareMcpAuthorizationRequest) SetResource(v *PrepareMcpAuthorizationRequestResource) *PrepareMcpAuthorizationRequest {
	s.Resource = v
	return s
}

func (s *PrepareMcpAuthorizationRequest) Validate() error {
	if s.Resource != nil {
		if err := s.Resource.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PrepareMcpAuthorizationRequestResource struct {
	// The resource ID, which is the cloud desktop pool ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dg-2i8qxpv6t1a03****
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The resource type. Currently, only DESKTOP_GROUP is supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// DESKTOP_GROUP
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
}

func (s PrepareMcpAuthorizationRequestResource) String() string {
	return dara.Prettify(s)
}

func (s PrepareMcpAuthorizationRequestResource) GoString() string {
	return s.String()
}

func (s *PrepareMcpAuthorizationRequestResource) GetResourceId() *string {
	return s.ResourceId
}

func (s *PrepareMcpAuthorizationRequestResource) GetResourceType() *string {
	return s.ResourceType
}

func (s *PrepareMcpAuthorizationRequestResource) SetResourceId(v string) *PrepareMcpAuthorizationRequestResource {
	s.ResourceId = &v
	return s
}

func (s *PrepareMcpAuthorizationRequestResource) SetResourceType(v string) *PrepareMcpAuthorizationRequestResource {
	s.ResourceType = &v
	return s
}

func (s *PrepareMcpAuthorizationRequestResource) Validate() error {
	return dara.Validate(s)
}

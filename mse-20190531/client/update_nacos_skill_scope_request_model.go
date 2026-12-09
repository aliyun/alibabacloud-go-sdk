// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNacosSkillScopeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *UpdateNacosSkillScopeRequest
	GetInstanceId() *string
	SetNamespaceId(v string) *UpdateNacosSkillScopeRequest
	GetNamespaceId() *string
	SetScope(v string) *UpdateNacosSkillScopeRequest
	GetScope() *string
	SetSkillName(v string) *UpdateNacosSkillScopeRequest
	GetSkillName() *string
}

type UpdateNacosSkillScopeRequest struct {
	// The Nacos instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// mse-cn-0d9example
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The namespace ID of the destination Nacos instance. Explicitly pass public for the default namespace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	NamespaceId *string `json:"NamespaceId,omitempty" xml:"NamespaceId,omitempty"`
	// The visibility.
	//
	// This parameter is required.
	//
	// example:
	//
	// PUBLIC
	Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
	// The skill name.
	//
	// This parameter is required.
	//
	// example:
	//
	// customer-service-skill
	SkillName *string `json:"SkillName,omitempty" xml:"SkillName,omitempty"`
}

func (s UpdateNacosSkillScopeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateNacosSkillScopeRequest) GoString() string {
	return s.String()
}

func (s *UpdateNacosSkillScopeRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpdateNacosSkillScopeRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *UpdateNacosSkillScopeRequest) GetScope() *string {
	return s.Scope
}

func (s *UpdateNacosSkillScopeRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *UpdateNacosSkillScopeRequest) SetInstanceId(v string) *UpdateNacosSkillScopeRequest {
	s.InstanceId = &v
	return s
}

func (s *UpdateNacosSkillScopeRequest) SetNamespaceId(v string) *UpdateNacosSkillScopeRequest {
	s.NamespaceId = &v
	return s
}

func (s *UpdateNacosSkillScopeRequest) SetScope(v string) *UpdateNacosSkillScopeRequest {
	s.Scope = &v
	return s
}

func (s *UpdateNacosSkillScopeRequest) SetSkillName(v string) *UpdateNacosSkillScopeRequest {
	s.SkillName = &v
	return s
}

func (s *UpdateNacosSkillScopeRequest) Validate() error {
	return dara.Validate(s)
}

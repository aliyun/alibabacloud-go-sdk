// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineNacosSkillRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *OfflineNacosSkillRequest
	GetInstanceId() *string
	SetNamespaceId(v string) *OfflineNacosSkillRequest
	GetNamespaceId() *string
	SetScope(v string) *OfflineNacosSkillRequest
	GetScope() *string
	SetSkillName(v string) *OfflineNacosSkillRequest
	GetSkillName() *string
	SetSkillVersion(v string) *OfflineNacosSkillRequest
	GetSkillVersion() *string
}

type OfflineNacosSkillRequest struct {
	// The ID of the Nacos instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// mse-cn-0d9example
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The namespace ID of the target Nacos instance. To use the default namespace, explicitly pass public.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	NamespaceId *string `json:"NamespaceId,omitempty" xml:"NamespaceId,omitempty"`
	// The scope of the operation: skill (the entire skill) or version (a specified version).
	//
	// example:
	//
	// version
	Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
	// The name of the skill.
	//
	// This parameter is required.
	//
	// example:
	//
	// customer-service-skill
	SkillName *string `json:"SkillName,omitempty" xml:"SkillName,omitempty"`
	// The version number. This parameter is required when the scope is set to version.
	//
	// example:
	//
	// 0.0.2
	SkillVersion *string `json:"SkillVersion,omitempty" xml:"SkillVersion,omitempty"`
}

func (s OfflineNacosSkillRequest) String() string {
	return dara.Prettify(s)
}

func (s OfflineNacosSkillRequest) GoString() string {
	return s.String()
}

func (s *OfflineNacosSkillRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *OfflineNacosSkillRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *OfflineNacosSkillRequest) GetScope() *string {
	return s.Scope
}

func (s *OfflineNacosSkillRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *OfflineNacosSkillRequest) GetSkillVersion() *string {
	return s.SkillVersion
}

func (s *OfflineNacosSkillRequest) SetInstanceId(v string) *OfflineNacosSkillRequest {
	s.InstanceId = &v
	return s
}

func (s *OfflineNacosSkillRequest) SetNamespaceId(v string) *OfflineNacosSkillRequest {
	s.NamespaceId = &v
	return s
}

func (s *OfflineNacosSkillRequest) SetScope(v string) *OfflineNacosSkillRequest {
	s.Scope = &v
	return s
}

func (s *OfflineNacosSkillRequest) SetSkillName(v string) *OfflineNacosSkillRequest {
	s.SkillName = &v
	return s
}

func (s *OfflineNacosSkillRequest) SetSkillVersion(v string) *OfflineNacosSkillRequest {
	s.SkillVersion = &v
	return s
}

func (s *OfflineNacosSkillRequest) Validate() error {
	return dara.Validate(s)
}

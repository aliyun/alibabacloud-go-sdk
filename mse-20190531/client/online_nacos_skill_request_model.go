// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnlineNacosSkillRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *OnlineNacosSkillRequest
	GetInstanceId() *string
	SetNamespaceId(v string) *OnlineNacosSkillRequest
	GetNamespaceId() *string
	SetScope(v string) *OnlineNacosSkillRequest
	GetScope() *string
	SetSkillName(v string) *OnlineNacosSkillRequest
	GetSkillName() *string
	SetSkillVersion(v string) *OnlineNacosSkillRequest
	GetSkillVersion() *string
}

type OnlineNacosSkillRequest struct {
	// The ID of the Nacos instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// mse-cn-0d9example
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The ID of the namespace in the target Nacos instance. To use the default namespace, explicitly pass public.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	NamespaceId *string `json:"NamespaceId,omitempty" xml:"NamespaceId,omitempty"`
	// The scope of the operation. Valid values: skill (the entire skill) and version (a specified version).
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

func (s OnlineNacosSkillRequest) String() string {
	return dara.Prettify(s)
}

func (s OnlineNacosSkillRequest) GoString() string {
	return s.String()
}

func (s *OnlineNacosSkillRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *OnlineNacosSkillRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *OnlineNacosSkillRequest) GetScope() *string {
	return s.Scope
}

func (s *OnlineNacosSkillRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *OnlineNacosSkillRequest) GetSkillVersion() *string {
	return s.SkillVersion
}

func (s *OnlineNacosSkillRequest) SetInstanceId(v string) *OnlineNacosSkillRequest {
	s.InstanceId = &v
	return s
}

func (s *OnlineNacosSkillRequest) SetNamespaceId(v string) *OnlineNacosSkillRequest {
	s.NamespaceId = &v
	return s
}

func (s *OnlineNacosSkillRequest) SetScope(v string) *OnlineNacosSkillRequest {
	s.Scope = &v
	return s
}

func (s *OnlineNacosSkillRequest) SetSkillName(v string) *OnlineNacosSkillRequest {
	s.SkillName = &v
	return s
}

func (s *OnlineNacosSkillRequest) SetSkillVersion(v string) *OnlineNacosSkillRequest {
	s.SkillVersion = &v
	return s
}

func (s *OnlineNacosSkillRequest) Validate() error {
	return dara.Validate(s)
}

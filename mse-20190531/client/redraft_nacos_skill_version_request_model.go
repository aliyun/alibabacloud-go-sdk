// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRedraftNacosSkillVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *RedraftNacosSkillVersionRequest
	GetInstanceId() *string
	SetNamespaceId(v string) *RedraftNacosSkillVersionRequest
	GetNamespaceId() *string
	SetSkillName(v string) *RedraftNacosSkillVersionRequest
	GetSkillName() *string
	SetSkillVersion(v string) *RedraftNacosSkillVersionRequest
	GetSkillVersion() *string
}

type RedraftNacosSkillVersionRequest struct {
	// The ID of the Nacos instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// mse-cn-0d9example
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The namespace ID of the destination Nacos instance. Specify public for the default namespace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	NamespaceId *string `json:"NamespaceId,omitempty" xml:"NamespaceId,omitempty"`
	// The name of the skill.
	//
	// This parameter is required.
	//
	// example:
	//
	// customer-service-skill
	SkillName *string `json:"SkillName,omitempty" xml:"SkillName,omitempty"`
	// The version number to re-edit.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0.0.2
	SkillVersion *string `json:"SkillVersion,omitempty" xml:"SkillVersion,omitempty"`
}

func (s RedraftNacosSkillVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s RedraftNacosSkillVersionRequest) GoString() string {
	return s.String()
}

func (s *RedraftNacosSkillVersionRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *RedraftNacosSkillVersionRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *RedraftNacosSkillVersionRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *RedraftNacosSkillVersionRequest) GetSkillVersion() *string {
	return s.SkillVersion
}

func (s *RedraftNacosSkillVersionRequest) SetInstanceId(v string) *RedraftNacosSkillVersionRequest {
	s.InstanceId = &v
	return s
}

func (s *RedraftNacosSkillVersionRequest) SetNamespaceId(v string) *RedraftNacosSkillVersionRequest {
	s.NamespaceId = &v
	return s
}

func (s *RedraftNacosSkillVersionRequest) SetSkillName(v string) *RedraftNacosSkillVersionRequest {
	s.SkillName = &v
	return s
}

func (s *RedraftNacosSkillVersionRequest) SetSkillVersion(v string) *RedraftNacosSkillVersionRequest {
	s.SkillVersion = &v
	return s
}

func (s *RedraftNacosSkillVersionRequest) Validate() error {
	return dara.Validate(s)
}

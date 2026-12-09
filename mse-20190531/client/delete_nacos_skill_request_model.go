// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteNacosSkillRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *DeleteNacosSkillRequest
	GetInstanceId() *string
	SetNamespaceId(v string) *DeleteNacosSkillRequest
	GetNamespaceId() *string
	SetSkillName(v string) *DeleteNacosSkillRequest
	GetSkillName() *string
}

type DeleteNacosSkillRequest struct {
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
	// The name of the skill.
	//
	// This parameter is required.
	//
	// example:
	//
	// customer-service-skill
	SkillName *string `json:"SkillName,omitempty" xml:"SkillName,omitempty"`
}

func (s DeleteNacosSkillRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteNacosSkillRequest) GoString() string {
	return s.String()
}

func (s *DeleteNacosSkillRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DeleteNacosSkillRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *DeleteNacosSkillRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *DeleteNacosSkillRequest) SetInstanceId(v string) *DeleteNacosSkillRequest {
	s.InstanceId = &v
	return s
}

func (s *DeleteNacosSkillRequest) SetNamespaceId(v string) *DeleteNacosSkillRequest {
	s.NamespaceId = &v
	return s
}

func (s *DeleteNacosSkillRequest) SetSkillName(v string) *DeleteNacosSkillRequest {
	s.SkillName = &v
	return s
}

func (s *DeleteNacosSkillRequest) Validate() error {
	return dara.Validate(s)
}

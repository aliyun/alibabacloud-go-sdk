// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitNacosSkillVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *SubmitNacosSkillVersionRequest
	GetInstanceId() *string
	SetNamespaceId(v string) *SubmitNacosSkillVersionRequest
	GetNamespaceId() *string
	SetSkillName(v string) *SubmitNacosSkillVersionRequest
	GetSkillName() *string
	SetSkillVersion(v string) *SubmitNacosSkillVersionRequest
	GetSkillVersion() *string
}

type SubmitNacosSkillVersionRequest struct {
	// The ID of the Nacos instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// mse-cn-0d9example
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The namespace ID of the target Nacos instance. For the default namespace, explicitly pass public.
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
	// The draft version number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0.0.2
	SkillVersion *string `json:"SkillVersion,omitempty" xml:"SkillVersion,omitempty"`
}

func (s SubmitNacosSkillVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitNacosSkillVersionRequest) GoString() string {
	return s.String()
}

func (s *SubmitNacosSkillVersionRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *SubmitNacosSkillVersionRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *SubmitNacosSkillVersionRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *SubmitNacosSkillVersionRequest) GetSkillVersion() *string {
	return s.SkillVersion
}

func (s *SubmitNacosSkillVersionRequest) SetInstanceId(v string) *SubmitNacosSkillVersionRequest {
	s.InstanceId = &v
	return s
}

func (s *SubmitNacosSkillVersionRequest) SetNamespaceId(v string) *SubmitNacosSkillVersionRequest {
	s.NamespaceId = &v
	return s
}

func (s *SubmitNacosSkillVersionRequest) SetSkillName(v string) *SubmitNacosSkillVersionRequest {
	s.SkillName = &v
	return s
}

func (s *SubmitNacosSkillVersionRequest) SetSkillVersion(v string) *SubmitNacosSkillVersionRequest {
	s.SkillVersion = &v
	return s
}

func (s *SubmitNacosSkillVersionRequest) Validate() error {
	return dara.Validate(s)
}

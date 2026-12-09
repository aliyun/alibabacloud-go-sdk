// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetNacosSkillDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *GetNacosSkillDetailRequest
	GetInstanceId() *string
	SetNamespaceId(v string) *GetNacosSkillDetailRequest
	GetNamespaceId() *string
	SetSkillName(v string) *GetNacosSkillDetailRequest
	GetSkillName() *string
}

type GetNacosSkillDetailRequest struct {
	// The ID of the Nacos instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// mse-cn-0d9example
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The namespace ID of the target Nacos instance. Explicitly pass public for the default namespace.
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

func (s GetNacosSkillDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetNacosSkillDetailRequest) GoString() string {
	return s.String()
}

func (s *GetNacosSkillDetailRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetNacosSkillDetailRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *GetNacosSkillDetailRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *GetNacosSkillDetailRequest) SetInstanceId(v string) *GetNacosSkillDetailRequest {
	s.InstanceId = &v
	return s
}

func (s *GetNacosSkillDetailRequest) SetNamespaceId(v string) *GetNacosSkillDetailRequest {
	s.NamespaceId = &v
	return s
}

func (s *GetNacosSkillDetailRequest) SetSkillName(v string) *GetNacosSkillDetailRequest {
	s.SkillName = &v
	return s
}

func (s *GetNacosSkillDetailRequest) Validate() error {
	return dara.Validate(s)
}

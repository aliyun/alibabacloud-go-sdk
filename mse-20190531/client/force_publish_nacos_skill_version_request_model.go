// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iForcePublishNacosSkillVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *ForcePublishNacosSkillVersionRequest
	GetInstanceId() *string
	SetNamespaceId(v string) *ForcePublishNacosSkillVersionRequest
	GetNamespaceId() *string
	SetSkillName(v string) *ForcePublishNacosSkillVersionRequest
	GetSkillName() *string
	SetSkillVersion(v string) *ForcePublishNacosSkillVersionRequest
	GetSkillVersion() *string
	SetUpdateLatestLabel(v bool) *ForcePublishNacosSkillVersionRequest
	GetUpdateLatestLabel() *bool
}

type ForcePublishNacosSkillVersionRequest struct {
	// The ID of the Nacos instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// mse-cn-0d9example
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The ID of the namespace in the target Nacos instance. To use the default namespace, explicitly set this parameter to public.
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
	// The version number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0.0.2
	SkillVersion *string `json:"SkillVersion,omitempty" xml:"SkillVersion,omitempty"`
	// Specifies whether to update the latest label.
	//
	// example:
	//
	// true
	UpdateLatestLabel *bool `json:"UpdateLatestLabel,omitempty" xml:"UpdateLatestLabel,omitempty"`
}

func (s ForcePublishNacosSkillVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s ForcePublishNacosSkillVersionRequest) GoString() string {
	return s.String()
}

func (s *ForcePublishNacosSkillVersionRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ForcePublishNacosSkillVersionRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *ForcePublishNacosSkillVersionRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *ForcePublishNacosSkillVersionRequest) GetSkillVersion() *string {
	return s.SkillVersion
}

func (s *ForcePublishNacosSkillVersionRequest) GetUpdateLatestLabel() *bool {
	return s.UpdateLatestLabel
}

func (s *ForcePublishNacosSkillVersionRequest) SetInstanceId(v string) *ForcePublishNacosSkillVersionRequest {
	s.InstanceId = &v
	return s
}

func (s *ForcePublishNacosSkillVersionRequest) SetNamespaceId(v string) *ForcePublishNacosSkillVersionRequest {
	s.NamespaceId = &v
	return s
}

func (s *ForcePublishNacosSkillVersionRequest) SetSkillName(v string) *ForcePublishNacosSkillVersionRequest {
	s.SkillName = &v
	return s
}

func (s *ForcePublishNacosSkillVersionRequest) SetSkillVersion(v string) *ForcePublishNacosSkillVersionRequest {
	s.SkillVersion = &v
	return s
}

func (s *ForcePublishNacosSkillVersionRequest) SetUpdateLatestLabel(v bool) *ForcePublishNacosSkillVersionRequest {
	s.UpdateLatestLabel = &v
	return s
}

func (s *ForcePublishNacosSkillVersionRequest) Validate() error {
	return dara.Validate(s)
}

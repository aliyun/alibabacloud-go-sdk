// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPublishNacosSkillVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *PublishNacosSkillVersionRequest
	GetInstanceId() *string
	SetNamespaceId(v string) *PublishNacosSkillVersionRequest
	GetNamespaceId() *string
	SetSkillName(v string) *PublishNacosSkillVersionRequest
	GetSkillName() *string
	SetSkillVersion(v string) *PublishNacosSkillVersionRequest
	GetSkillVersion() *string
	SetUpdateLatestLabel(v bool) *PublishNacosSkillVersionRequest
	GetUpdateLatestLabel() *bool
}

type PublishNacosSkillVersionRequest struct {
	// The Nacos instance ID.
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
	// The skill name.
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

func (s PublishNacosSkillVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s PublishNacosSkillVersionRequest) GoString() string {
	return s.String()
}

func (s *PublishNacosSkillVersionRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *PublishNacosSkillVersionRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *PublishNacosSkillVersionRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *PublishNacosSkillVersionRequest) GetSkillVersion() *string {
	return s.SkillVersion
}

func (s *PublishNacosSkillVersionRequest) GetUpdateLatestLabel() *bool {
	return s.UpdateLatestLabel
}

func (s *PublishNacosSkillVersionRequest) SetInstanceId(v string) *PublishNacosSkillVersionRequest {
	s.InstanceId = &v
	return s
}

func (s *PublishNacosSkillVersionRequest) SetNamespaceId(v string) *PublishNacosSkillVersionRequest {
	s.NamespaceId = &v
	return s
}

func (s *PublishNacosSkillVersionRequest) SetSkillName(v string) *PublishNacosSkillVersionRequest {
	s.SkillName = &v
	return s
}

func (s *PublishNacosSkillVersionRequest) SetSkillVersion(v string) *PublishNacosSkillVersionRequest {
	s.SkillVersion = &v
	return s
}

func (s *PublishNacosSkillVersionRequest) SetUpdateLatestLabel(v bool) *PublishNacosSkillVersionRequest {
	s.UpdateLatestLabel = &v
	return s
}

func (s *PublishNacosSkillVersionRequest) Validate() error {
	return dara.Validate(s)
}

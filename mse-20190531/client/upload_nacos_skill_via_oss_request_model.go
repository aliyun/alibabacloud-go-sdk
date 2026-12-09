// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadNacosSkillViaOssRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommitMsg(v string) *UploadNacosSkillViaOssRequest
	GetCommitMsg() *string
	SetInstanceId(v string) *UploadNacosSkillViaOssRequest
	GetInstanceId() *string
	SetNamespaceId(v string) *UploadNacosSkillViaOssRequest
	GetNamespaceId() *string
	SetOssObjectName(v string) *UploadNacosSkillViaOssRequest
	GetOssObjectName() *string
	SetOverwrite(v bool) *UploadNacosSkillViaOssRequest
	GetOverwrite() *bool
	SetTargetVersion(v string) *UploadNacosSkillViaOssRequest
	GetTargetVersion() *string
}

type UploadNacosSkillViaOssRequest struct {
	// The commit message for the current skill upload.
	//
	// example:
	//
	// Upload customer service skill version 1.0.0
	CommitMsg *string `json:"CommitMsg,omitempty" xml:"CommitMsg,omitempty"`
	// The ID of the Nacos instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// mse-cn-0d9example
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The ID of the namespace in the destination Nacos instance. To use the default namespace, explicitly pass public.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	NamespaceId *string `json:"NamespaceId,omitempty" xml:"NamespaceId,omitempty"`
	// The name of the OSS object that stores the skill ZIP file to be uploaded.
	//
	// This parameter is required.
	//
	// example:
	//
	// skills/customer-service-skill.zip
	OssObjectName *string `json:"OssObjectName,omitempty" xml:"OssObjectName,omitempty"`
	// Specifies whether to overwrite an existing skill. Default value: false.
	//
	// example:
	//
	// false
	Overwrite *bool `json:"Overwrite,omitempty" xml:"Overwrite,omitempty"`
	// Specifies the target version to upload. This parameter is optional and serves as a fallback when no version information is included in the ZIP file.
	//
	// example:
	//
	// 1.0.0
	TargetVersion *string `json:"TargetVersion,omitempty" xml:"TargetVersion,omitempty"`
}

func (s UploadNacosSkillViaOssRequest) String() string {
	return dara.Prettify(s)
}

func (s UploadNacosSkillViaOssRequest) GoString() string {
	return s.String()
}

func (s *UploadNacosSkillViaOssRequest) GetCommitMsg() *string {
	return s.CommitMsg
}

func (s *UploadNacosSkillViaOssRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UploadNacosSkillViaOssRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *UploadNacosSkillViaOssRequest) GetOssObjectName() *string {
	return s.OssObjectName
}

func (s *UploadNacosSkillViaOssRequest) GetOverwrite() *bool {
	return s.Overwrite
}

func (s *UploadNacosSkillViaOssRequest) GetTargetVersion() *string {
	return s.TargetVersion
}

func (s *UploadNacosSkillViaOssRequest) SetCommitMsg(v string) *UploadNacosSkillViaOssRequest {
	s.CommitMsg = &v
	return s
}

func (s *UploadNacosSkillViaOssRequest) SetInstanceId(v string) *UploadNacosSkillViaOssRequest {
	s.InstanceId = &v
	return s
}

func (s *UploadNacosSkillViaOssRequest) SetNamespaceId(v string) *UploadNacosSkillViaOssRequest {
	s.NamespaceId = &v
	return s
}

func (s *UploadNacosSkillViaOssRequest) SetOssObjectName(v string) *UploadNacosSkillViaOssRequest {
	s.OssObjectName = &v
	return s
}

func (s *UploadNacosSkillViaOssRequest) SetOverwrite(v bool) *UploadNacosSkillViaOssRequest {
	s.Overwrite = &v
	return s
}

func (s *UploadNacosSkillViaOssRequest) SetTargetVersion(v string) *UploadNacosSkillViaOssRequest {
	s.TargetVersion = &v
	return s
}

func (s *UploadNacosSkillViaOssRequest) Validate() error {
	return dara.Validate(s)
}

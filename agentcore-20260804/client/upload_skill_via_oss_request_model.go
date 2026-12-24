// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadSkillViaOssRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UploadSkillViaOssRequestBody) *UploadSkillViaOssRequest
	GetBody() *UploadSkillViaOssRequestBody
}

type UploadSkillViaOssRequest struct {
	// The request body.
	Body *UploadSkillViaOssRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s UploadSkillViaOssRequest) String() string {
	return dara.Prettify(s)
}

func (s UploadSkillViaOssRequest) GoString() string {
	return s.String()
}

func (s *UploadSkillViaOssRequest) GetBody() *UploadSkillViaOssRequestBody {
	return s.Body
}

func (s *UploadSkillViaOssRequest) SetBody(v *UploadSkillViaOssRequestBody) *UploadSkillViaOssRequest {
	s.Body = v
	return s
}

func (s *UploadSkillViaOssRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UploadSkillViaOssRequestBody struct {
	// The commit message.
	//
	// example:
	//
	// Update documentation
	CommitMsg *string `json:"commitMsg,omitempty" xml:"commitMsg,omitempty"`
	// The display name of the skill. This parameter is optional. The name can be up to 128 Unicode characters in length and cannot contain line breaks or control characters.
	//
	// example:
	//
	// Code Review Assistant
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The name of the OSS object.
	//
	// This parameter is required.
	//
	// example:
	//
	// imports/example.zip
	OssObjectName *string `json:"ossObjectName,omitempty" xml:"ossObjectName,omitempty"`
	// Specifies whether to overwrite an existing skill. Default value: false.
	//
	// example:
	//
	// false
	Overwrite *bool `json:"overwrite,omitempty" xml:"overwrite,omitempty"`
	// Specifies the target version for the upload. This parameter is optional and serves as a fallback when the ZIP file does not contain version information.
	//
	// example:
	//
	// 1.0.0
	TargetVersion *string `json:"targetVersion,omitempty" xml:"targetVersion,omitempty"`
}

func (s UploadSkillViaOssRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UploadSkillViaOssRequestBody) GoString() string {
	return s.String()
}

func (s *UploadSkillViaOssRequestBody) GetCommitMsg() *string {
	return s.CommitMsg
}

func (s *UploadSkillViaOssRequestBody) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UploadSkillViaOssRequestBody) GetOssObjectName() *string {
	return s.OssObjectName
}

func (s *UploadSkillViaOssRequestBody) GetOverwrite() *bool {
	return s.Overwrite
}

func (s *UploadSkillViaOssRequestBody) GetTargetVersion() *string {
	return s.TargetVersion
}

func (s *UploadSkillViaOssRequestBody) SetCommitMsg(v string) *UploadSkillViaOssRequestBody {
	s.CommitMsg = &v
	return s
}

func (s *UploadSkillViaOssRequestBody) SetDisplayName(v string) *UploadSkillViaOssRequestBody {
	s.DisplayName = &v
	return s
}

func (s *UploadSkillViaOssRequestBody) SetOssObjectName(v string) *UploadSkillViaOssRequestBody {
	s.OssObjectName = &v
	return s
}

func (s *UploadSkillViaOssRequestBody) SetOverwrite(v bool) *UploadSkillViaOssRequestBody {
	s.Overwrite = &v
	return s
}

func (s *UploadSkillViaOssRequestBody) SetTargetVersion(v string) *UploadSkillViaOssRequestBody {
	s.TargetVersion = &v
	return s
}

func (s *UploadSkillViaOssRequestBody) Validate() error {
	return dara.Validate(s)
}

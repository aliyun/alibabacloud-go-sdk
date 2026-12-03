// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUploadShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateUploadShrinkRequest
	GetClientToken() *string
	SetFileName(v string) *CreateUploadShrinkRequest
	GetFileName() *string
	SetPurpose(v string) *CreateUploadShrinkRequest
	GetPurpose() *string
	SetSha256(v string) *CreateUploadShrinkRequest
	GetSha256() *string
	SetSizeBytes(v int64) *CreateUploadShrinkRequest
	GetSizeBytes() *int64
	SetTargetRefShrink(v string) *CreateUploadShrinkRequest
	GetTargetRefShrink() *string
	SetWorkspaceId(v string) *CreateUploadShrinkRequest
	GetWorkspaceId() *string
}

type CreateUploadShrinkRequest struct {
	// 幂等标识，长度为 1 至 128 个字符，禁止 U+0000 至 U+001F 及 U+007F 控制字符，由 ATS 后端在业务执行前校验。
	//
	// This parameter is required.
	//
	// example:
	//
	// login-regression-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// 文件名
	//
	// This parameter is required.
	//
	// example:
	//
	// login.md
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// 上传用途
	//
	// This parameter is required.
	//
	// example:
	//
	// CHAT_ATTACHMENT
	Purpose *string `json:"Purpose,omitempty" xml:"Purpose,omitempty"`
	// 文件 SHA-256 摘要，必须为 64 位十六进制字符串，格式由 ATS 后端在业务执行前校验。
	//
	// This parameter is required.
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	Sha256 *string `json:"Sha256,omitempty" xml:"Sha256,omitempty"`
	// 文件字节数
	//
	// This parameter is required.
	//
	// example:
	//
	// 128
	SizeBytes *int64 `json:"SizeBytes,omitempty" xml:"SizeBytes,omitempty"`
	// 目标引用。
	TargetRefShrink *string `json:"TargetRef,omitempty" xml:"TargetRef,omitempty"`
	// UUID 标识
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s CreateUploadShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateUploadShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateUploadShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateUploadShrinkRequest) GetFileName() *string {
	return s.FileName
}

func (s *CreateUploadShrinkRequest) GetPurpose() *string {
	return s.Purpose
}

func (s *CreateUploadShrinkRequest) GetSha256() *string {
	return s.Sha256
}

func (s *CreateUploadShrinkRequest) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *CreateUploadShrinkRequest) GetTargetRefShrink() *string {
	return s.TargetRefShrink
}

func (s *CreateUploadShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateUploadShrinkRequest) SetClientToken(v string) *CreateUploadShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateUploadShrinkRequest) SetFileName(v string) *CreateUploadShrinkRequest {
	s.FileName = &v
	return s
}

func (s *CreateUploadShrinkRequest) SetPurpose(v string) *CreateUploadShrinkRequest {
	s.Purpose = &v
	return s
}

func (s *CreateUploadShrinkRequest) SetSha256(v string) *CreateUploadShrinkRequest {
	s.Sha256 = &v
	return s
}

func (s *CreateUploadShrinkRequest) SetSizeBytes(v int64) *CreateUploadShrinkRequest {
	s.SizeBytes = &v
	return s
}

func (s *CreateUploadShrinkRequest) SetTargetRefShrink(v string) *CreateUploadShrinkRequest {
	s.TargetRefShrink = &v
	return s
}

func (s *CreateUploadShrinkRequest) SetWorkspaceId(v string) *CreateUploadShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *CreateUploadShrinkRequest) Validate() error {
	return dara.Validate(s)
}

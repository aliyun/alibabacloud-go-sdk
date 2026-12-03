// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUploadRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateUploadRequest
	GetClientToken() *string
	SetFileName(v string) *CreateUploadRequest
	GetFileName() *string
	SetPurpose(v string) *CreateUploadRequest
	GetPurpose() *string
	SetSha256(v string) *CreateUploadRequest
	GetSha256() *string
	SetSizeBytes(v int64) *CreateUploadRequest
	GetSizeBytes() *int64
	SetTargetRef(v *CreateUploadRequestTargetRef) *CreateUploadRequest
	GetTargetRef() *CreateUploadRequestTargetRef
	SetWorkspaceId(v string) *CreateUploadRequest
	GetWorkspaceId() *string
}

type CreateUploadRequest struct {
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
	TargetRef *CreateUploadRequestTargetRef `json:"TargetRef,omitempty" xml:"TargetRef,omitempty" type:"Struct"`
	// UUID 标识
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s CreateUploadRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateUploadRequest) GoString() string {
	return s.String()
}

func (s *CreateUploadRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateUploadRequest) GetFileName() *string {
	return s.FileName
}

func (s *CreateUploadRequest) GetPurpose() *string {
	return s.Purpose
}

func (s *CreateUploadRequest) GetSha256() *string {
	return s.Sha256
}

func (s *CreateUploadRequest) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *CreateUploadRequest) GetTargetRef() *CreateUploadRequestTargetRef {
	return s.TargetRef
}

func (s *CreateUploadRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateUploadRequest) SetClientToken(v string) *CreateUploadRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateUploadRequest) SetFileName(v string) *CreateUploadRequest {
	s.FileName = &v
	return s
}

func (s *CreateUploadRequest) SetPurpose(v string) *CreateUploadRequest {
	s.Purpose = &v
	return s
}

func (s *CreateUploadRequest) SetSha256(v string) *CreateUploadRequest {
	s.Sha256 = &v
	return s
}

func (s *CreateUploadRequest) SetSizeBytes(v int64) *CreateUploadRequest {
	s.SizeBytes = &v
	return s
}

func (s *CreateUploadRequest) SetTargetRef(v *CreateUploadRequestTargetRef) *CreateUploadRequest {
	s.TargetRef = v
	return s
}

func (s *CreateUploadRequest) SetWorkspaceId(v string) *CreateUploadRequest {
	s.WorkspaceId = &v
	return s
}

func (s *CreateUploadRequest) Validate() error {
	if s.TargetRef != nil {
		if err := s.TargetRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateUploadRequestTargetRef struct {
	// SHA256 十六进制摘要
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// 领域返回的不透明标识
	//
	// This parameter is required.
	//
	// example:
	//
	// 124f1851-aa33-5046-9089-7cbf1149338e
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// 对象类型
	//
	// This parameter is required.
	//
	// example:
	//
	// web_app
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// 引用来源
	//
	// This parameter is required.
	//
	// example:
	//
	// current_object
	RefType *string `json:"RefType,omitempty" xml:"RefType,omitempty"`
	// 读取响应给出的当前修订
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s CreateUploadRequestTargetRef) String() string {
	return dara.Prettify(s)
}

func (s CreateUploadRequestTargetRef) GoString() string {
	return s.String()
}

func (s *CreateUploadRequestTargetRef) GetDigest() *string {
	return s.Digest
}

func (s *CreateUploadRequestTargetRef) GetId() *string {
	return s.Id
}

func (s *CreateUploadRequestTargetRef) GetObjectType() *string {
	return s.ObjectType
}

func (s *CreateUploadRequestTargetRef) GetRefType() *string {
	return s.RefType
}

func (s *CreateUploadRequestTargetRef) GetRevision() *int64 {
	return s.Revision
}

func (s *CreateUploadRequestTargetRef) SetDigest(v string) *CreateUploadRequestTargetRef {
	s.Digest = &v
	return s
}

func (s *CreateUploadRequestTargetRef) SetId(v string) *CreateUploadRequestTargetRef {
	s.Id = &v
	return s
}

func (s *CreateUploadRequestTargetRef) SetObjectType(v string) *CreateUploadRequestTargetRef {
	s.ObjectType = &v
	return s
}

func (s *CreateUploadRequestTargetRef) SetRefType(v string) *CreateUploadRequestTargetRef {
	s.RefType = &v
	return s
}

func (s *CreateUploadRequestTargetRef) SetRevision(v int64) *CreateUploadRequestTargetRef {
	s.Revision = &v
	return s
}

func (s *CreateUploadRequestTargetRef) Validate() error {
	return dara.Validate(s)
}

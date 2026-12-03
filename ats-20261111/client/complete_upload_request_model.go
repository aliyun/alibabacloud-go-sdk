// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCompleteUploadRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CompleteUploadRequest
	GetClientToken() *string
	SetUploadId(v string) *CompleteUploadRequest
	GetUploadId() *string
	SetWorkspaceId(v string) *CompleteUploadRequest
	GetWorkspaceId() *string
}

type CompleteUploadRequest struct {
	// 同一逻辑请求重试保持不变
	//
	// This parameter is required.
	//
	// example:
	//
	// login-regression-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// 领域返回的不透明标识
	//
	// This parameter is required.
	//
	// example:
	//
	// 62911584-31ea-5300-a449-e1d87f2cb843
	UploadId *string `json:"UploadId,omitempty" xml:"UploadId,omitempty"`
	// UUID 标识
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s CompleteUploadRequest) String() string {
	return dara.Prettify(s)
}

func (s CompleteUploadRequest) GoString() string {
	return s.String()
}

func (s *CompleteUploadRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CompleteUploadRequest) GetUploadId() *string {
	return s.UploadId
}

func (s *CompleteUploadRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CompleteUploadRequest) SetClientToken(v string) *CompleteUploadRequest {
	s.ClientToken = &v
	return s
}

func (s *CompleteUploadRequest) SetUploadId(v string) *CompleteUploadRequest {
	s.UploadId = &v
	return s
}

func (s *CompleteUploadRequest) SetWorkspaceId(v string) *CompleteUploadRequest {
	s.WorkspaceId = &v
	return s
}

func (s *CompleteUploadRequest) Validate() error {
	return dara.Validate(s)
}

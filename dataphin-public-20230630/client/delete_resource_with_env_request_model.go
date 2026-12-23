// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteResourceWithEnvRequest interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *DeleteResourceWithEnvRequest
	GetComment() *string
	SetEnv(v string) *DeleteResourceWithEnvRequest
	GetEnv() *string
	SetId(v int64) *DeleteResourceWithEnvRequest
	GetId() *int64
	SetOpTenantId(v int64) *DeleteResourceWithEnvRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *DeleteResourceWithEnvRequest
	GetOpUserId() *string
	SetProjectId(v int64) *DeleteResourceWithEnvRequest
	GetProjectId() *int64
}

type DeleteResourceWithEnvRequest struct {
	// The comment.
	//
	// This parameter is required.
	//
	// example:
	//
	// Test
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The environment identifier. Valid values: DEV and PROD. If this parameter is not specified, the default environment logic of the project is used.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The resource file ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10300010201
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operator ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The project ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1030111021
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DeleteResourceWithEnvRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteResourceWithEnvRequest) GoString() string {
	return s.String()
}

func (s *DeleteResourceWithEnvRequest) GetComment() *string {
	return s.Comment
}

func (s *DeleteResourceWithEnvRequest) GetEnv() *string {
	return s.Env
}

func (s *DeleteResourceWithEnvRequest) GetId() *int64 {
	return s.Id
}

func (s *DeleteResourceWithEnvRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *DeleteResourceWithEnvRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *DeleteResourceWithEnvRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *DeleteResourceWithEnvRequest) SetComment(v string) *DeleteResourceWithEnvRequest {
	s.Comment = &v
	return s
}

func (s *DeleteResourceWithEnvRequest) SetEnv(v string) *DeleteResourceWithEnvRequest {
	s.Env = &v
	return s
}

func (s *DeleteResourceWithEnvRequest) SetId(v int64) *DeleteResourceWithEnvRequest {
	s.Id = &v
	return s
}

func (s *DeleteResourceWithEnvRequest) SetOpTenantId(v int64) *DeleteResourceWithEnvRequest {
	s.OpTenantId = &v
	return s
}

func (s *DeleteResourceWithEnvRequest) SetOpUserId(v string) *DeleteResourceWithEnvRequest {
	s.OpUserId = &v
	return s
}

func (s *DeleteResourceWithEnvRequest) SetProjectId(v int64) *DeleteResourceWithEnvRequest {
	s.ProjectId = &v
	return s
}

func (s *DeleteResourceWithEnvRequest) Validate() error {
	return dara.Validate(s)
}

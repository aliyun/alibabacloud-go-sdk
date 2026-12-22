// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteFactTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeleteComment(v string) *DeleteFactTableRequest
	GetDeleteComment() *string
	SetModelId(v int64) *DeleteFactTableRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *DeleteFactTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *DeleteFactTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *DeleteFactTableRequest
	GetProjectId() *int64
}

type DeleteFactTableRequest struct {
	// Optional. The reason for deletion or change description. The value can be up to 128 characters in length. If this parameter is omitted, an empty string is used.
	//
	// example:
	//
	// c21c3ac0a
	DeleteComment *string `json:"DeleteComment,omitempty" xml:"DeleteComment,omitempty"`
	// Required. The ModelId of the fact table. You can obtain this value from the FACT row in the response of CreateFactTable or ListLogicalTables.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operating user.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the target project. In basic mode, the operation is performed on the production environment. In standard mode, the operation is performed on the development environment. You do not need to specify the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DeleteFactTableRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteFactTableRequest) GoString() string {
	return s.String()
}

func (s *DeleteFactTableRequest) GetDeleteComment() *string {
	return s.DeleteComment
}

func (s *DeleteFactTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *DeleteFactTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *DeleteFactTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *DeleteFactTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *DeleteFactTableRequest) SetDeleteComment(v string) *DeleteFactTableRequest {
	s.DeleteComment = &v
	return s
}

func (s *DeleteFactTableRequest) SetModelId(v int64) *DeleteFactTableRequest {
	s.ModelId = &v
	return s
}

func (s *DeleteFactTableRequest) SetOpTenantId(v int64) *DeleteFactTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *DeleteFactTableRequest) SetOpUserId(v string) *DeleteFactTableRequest {
	s.OpUserId = &v
	return s
}

func (s *DeleteFactTableRequest) SetProjectId(v int64) *DeleteFactTableRequest {
	s.ProjectId = &v
	return s
}

func (s *DeleteFactTableRequest) Validate() error {
	return dara.Validate(s)
}

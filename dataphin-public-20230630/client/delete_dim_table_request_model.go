// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDimTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeleteComment(v string) *DeleteDimTableRequest
	GetDeleteComment() *string
	SetModelId(v int64) *DeleteDimTableRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *DeleteDimTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *DeleteDimTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *DeleteDimTableRequest
	GetProjectId() *int64
}

type DeleteDimTableRequest struct {
	// Optional. The reason for deletion or change description. Maximum 128 characters. An empty string is used if omitted.
	//
	// example:
	//
	// c21c3ac0a
	DeleteComment *string `json:"DeleteComment,omitempty" xml:"DeleteComment,omitempty"`
	// Required. The ModelId of the dimension table. You can obtain this value from the DIM row in the response of CreateDimTable or ListLogicalTables.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223396
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operating user ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the target project. In basic mode, the operation applies to the production environment. In standard mode, the operation applies to the development environment. The Env parameter is not required.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DeleteDimTableRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteDimTableRequest) GoString() string {
	return s.String()
}

func (s *DeleteDimTableRequest) GetDeleteComment() *string {
	return s.DeleteComment
}

func (s *DeleteDimTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *DeleteDimTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *DeleteDimTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *DeleteDimTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *DeleteDimTableRequest) SetDeleteComment(v string) *DeleteDimTableRequest {
	s.DeleteComment = &v
	return s
}

func (s *DeleteDimTableRequest) SetModelId(v int64) *DeleteDimTableRequest {
	s.ModelId = &v
	return s
}

func (s *DeleteDimTableRequest) SetOpTenantId(v int64) *DeleteDimTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *DeleteDimTableRequest) SetOpUserId(v string) *DeleteDimTableRequest {
	s.OpUserId = &v
	return s
}

func (s *DeleteDimTableRequest) SetProjectId(v int64) *DeleteDimTableRequest {
	s.ProjectId = &v
	return s
}

func (s *DeleteDimTableRequest) Validate() error {
	return dara.Validate(s)
}

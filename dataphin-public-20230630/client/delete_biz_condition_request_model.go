// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteBizConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizConditionId(v int64) *DeleteBizConditionRequest
	GetBizConditionId() *int64
	SetDeleteComment(v string) *DeleteBizConditionRequest
	GetDeleteComment() *string
	SetOpTenantId(v int64) *DeleteBizConditionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *DeleteBizConditionRequest
	GetOpUserId() *string
	SetProjectId(v int64) *DeleteBizConditionRequest
	GetProjectId() *int64
}

type DeleteBizConditionRequest struct {
	// Required. The ID of the basic or composite business filter. You can obtain the ID from the creation result or ListBizCondition.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223532
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// Optional. The reason for deletion or change description. The maximum length is 128 characters. An empty string is used if omitted.
	//
	// example:
	//
	// c21c3ac0a
	DeleteComment *string `json:"DeleteComment,omitempty" xml:"DeleteComment,omitempty"`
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
	// Required. The positive integer ID of the target project. In basic mode, this operates on the production environment. In standard mode, this operates on the development environment. You do not need to specify Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DeleteBizConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteBizConditionRequest) GoString() string {
	return s.String()
}

func (s *DeleteBizConditionRequest) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *DeleteBizConditionRequest) GetDeleteComment() *string {
	return s.DeleteComment
}

func (s *DeleteBizConditionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *DeleteBizConditionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *DeleteBizConditionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *DeleteBizConditionRequest) SetBizConditionId(v int64) *DeleteBizConditionRequest {
	s.BizConditionId = &v
	return s
}

func (s *DeleteBizConditionRequest) SetDeleteComment(v string) *DeleteBizConditionRequest {
	s.DeleteComment = &v
	return s
}

func (s *DeleteBizConditionRequest) SetOpTenantId(v int64) *DeleteBizConditionRequest {
	s.OpTenantId = &v
	return s
}

func (s *DeleteBizConditionRequest) SetOpUserId(v string) *DeleteBizConditionRequest {
	s.OpUserId = &v
	return s
}

func (s *DeleteBizConditionRequest) SetProjectId(v int64) *DeleteBizConditionRequest {
	s.ProjectId = &v
	return s
}

func (s *DeleteBizConditionRequest) Validate() error {
	return dara.Validate(s)
}

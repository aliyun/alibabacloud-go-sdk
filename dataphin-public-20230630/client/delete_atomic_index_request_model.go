// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAtomicIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAtomicIndexId(v int64) *DeleteAtomicIndexRequest
	GetAtomicIndexId() *int64
	SetDeleteComment(v string) *DeleteAtomicIndexRequest
	GetDeleteComment() *string
	SetOpTenantId(v int64) *DeleteAtomicIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *DeleteAtomicIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *DeleteAtomicIndexRequest
	GetProjectId() *int64
}

type DeleteAtomicIndexRequest struct {
	// Required. The ID of the native or derived atomic metric. You can obtain the ID from ListAtomicIndex. Do not pass the ID of a derived metric.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// Optional. The reason for deletion or the description of the change. The value can be up to 128 characters in length. If this parameter is omitted, an empty string is used.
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
	// The ID of the operating user.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the target project. In basic mode, this parameter specifies the production environment. In standard mode, this parameter specifies the development environment. You do not need to pass Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DeleteAtomicIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAtomicIndexRequest) GoString() string {
	return s.String()
}

func (s *DeleteAtomicIndexRequest) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *DeleteAtomicIndexRequest) GetDeleteComment() *string {
	return s.DeleteComment
}

func (s *DeleteAtomicIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *DeleteAtomicIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *DeleteAtomicIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *DeleteAtomicIndexRequest) SetAtomicIndexId(v int64) *DeleteAtomicIndexRequest {
	s.AtomicIndexId = &v
	return s
}

func (s *DeleteAtomicIndexRequest) SetDeleteComment(v string) *DeleteAtomicIndexRequest {
	s.DeleteComment = &v
	return s
}

func (s *DeleteAtomicIndexRequest) SetOpTenantId(v int64) *DeleteAtomicIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *DeleteAtomicIndexRequest) SetOpUserId(v string) *DeleteAtomicIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *DeleteAtomicIndexRequest) SetProjectId(v int64) *DeleteAtomicIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *DeleteAtomicIndexRequest) Validate() error {
	return dara.Validate(s)
}

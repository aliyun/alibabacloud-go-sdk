// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineAtomicIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAtomicIndexId(v int64) *OfflineAtomicIndexRequest
	GetAtomicIndexId() *int64
	SetOfflineComment(v string) *OfflineAtomicIndexRequest
	GetOfflineComment() *string
	SetOpTenantId(v int64) *OfflineAtomicIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *OfflineAtomicIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *OfflineAtomicIndexRequest
	GetProjectId() *int64
}

type OfflineAtomicIndexRequest struct {
	// Required. The ID of the native or derived atomic metric. You can obtain the ID from ListAtomicIndex. Do not pass a derived metric ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
	// Optional. The reason for taking the metric offline or the change description. Maximum 128 characters. If omitted, an empty string is used.
	//
	// example:
	//
	// c21c3ac0a
	OfflineComment *string `json:"OfflineComment,omitempty" xml:"OfflineComment,omitempty"`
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
	// Required. The positive integer ID of the target project. In basic mode, the operation is performed in the production environment. In standard mode, the operation is performed in the development environment. You do not need to specify Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s OfflineAtomicIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s OfflineAtomicIndexRequest) GoString() string {
	return s.String()
}

func (s *OfflineAtomicIndexRequest) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *OfflineAtomicIndexRequest) GetOfflineComment() *string {
	return s.OfflineComment
}

func (s *OfflineAtomicIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *OfflineAtomicIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *OfflineAtomicIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *OfflineAtomicIndexRequest) SetAtomicIndexId(v int64) *OfflineAtomicIndexRequest {
	s.AtomicIndexId = &v
	return s
}

func (s *OfflineAtomicIndexRequest) SetOfflineComment(v string) *OfflineAtomicIndexRequest {
	s.OfflineComment = &v
	return s
}

func (s *OfflineAtomicIndexRequest) SetOpTenantId(v int64) *OfflineAtomicIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *OfflineAtomicIndexRequest) SetOpUserId(v string) *OfflineAtomicIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *OfflineAtomicIndexRequest) SetProjectId(v int64) *OfflineAtomicIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *OfflineAtomicIndexRequest) Validate() error {
	return dara.Validate(s)
}

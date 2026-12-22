// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAtomicIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAtomicIndexId(v int64) *SubmitAtomicIndexRequest
	GetAtomicIndexId() *int64
	SetOpTenantId(v int64) *SubmitAtomicIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *SubmitAtomicIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *SubmitAtomicIndexRequest
	GetProjectId() *int64
	SetSubmitComment(v string) *SubmitAtomicIndexRequest
	GetSubmitComment() *string
}

type SubmitAtomicIndexRequest struct {
	// Required. The ID of the native or derived atomic metric. You can obtain the ID from the ListAtomicIndex operation. You cannot pass the ID of a derived metric.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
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
	// Required. The positive integer ID of the target project. In basic mode, the operation is performed in the production environment. In standard mode, the operation is performed in the development environment. You do not need to pass the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Optional. The reason for submission or change description. The value can be up to 128 characters in length. If this parameter is omitted, an empty string is used.
	//
	// example:
	//
	// c21c3ac0a
	SubmitComment *string `json:"SubmitComment,omitempty" xml:"SubmitComment,omitempty"`
}

func (s SubmitAtomicIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitAtomicIndexRequest) GoString() string {
	return s.String()
}

func (s *SubmitAtomicIndexRequest) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *SubmitAtomicIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *SubmitAtomicIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *SubmitAtomicIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *SubmitAtomicIndexRequest) GetSubmitComment() *string {
	return s.SubmitComment
}

func (s *SubmitAtomicIndexRequest) SetAtomicIndexId(v int64) *SubmitAtomicIndexRequest {
	s.AtomicIndexId = &v
	return s
}

func (s *SubmitAtomicIndexRequest) SetOpTenantId(v int64) *SubmitAtomicIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *SubmitAtomicIndexRequest) SetOpUserId(v string) *SubmitAtomicIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *SubmitAtomicIndexRequest) SetProjectId(v int64) *SubmitAtomicIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *SubmitAtomicIndexRequest) SetSubmitComment(v string) *SubmitAtomicIndexRequest {
	s.SubmitComment = &v
	return s
}

func (s *SubmitAtomicIndexRequest) Validate() error {
	return dara.Validate(s)
}

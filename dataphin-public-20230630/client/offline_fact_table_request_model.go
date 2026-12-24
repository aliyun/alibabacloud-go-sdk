// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineFactTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetModelId(v int64) *OfflineFactTableRequest
	GetModelId() *int64
	SetOfflineComment(v string) *OfflineFactTableRequest
	GetOfflineComment() *string
	SetOpTenantId(v int64) *OfflineFactTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *OfflineFactTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *OfflineFactTableRequest
	GetProjectId() *int64
}

type OfflineFactTableRequest struct {
	// Required. The ModelId of the fact table. You can obtain it from the FACT row returned by CreateFactTable or ListLogicalTables.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// Optional. The reason for taking the table offline or the change description. The maximum length is 128 characters. If omitted, an empty string is used.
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
	// The ID of the operation user.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the target project. In basic mode, operations are performed in the production environment. In standard mode, operations are performed in the development environment. You do not need to specify Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s OfflineFactTableRequest) String() string {
	return dara.Prettify(s)
}

func (s OfflineFactTableRequest) GoString() string {
	return s.String()
}

func (s *OfflineFactTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *OfflineFactTableRequest) GetOfflineComment() *string {
	return s.OfflineComment
}

func (s *OfflineFactTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *OfflineFactTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *OfflineFactTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *OfflineFactTableRequest) SetModelId(v int64) *OfflineFactTableRequest {
	s.ModelId = &v
	return s
}

func (s *OfflineFactTableRequest) SetOfflineComment(v string) *OfflineFactTableRequest {
	s.OfflineComment = &v
	return s
}

func (s *OfflineFactTableRequest) SetOpTenantId(v int64) *OfflineFactTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *OfflineFactTableRequest) SetOpUserId(v string) *OfflineFactTableRequest {
	s.OpUserId = &v
	return s
}

func (s *OfflineFactTableRequest) SetProjectId(v int64) *OfflineFactTableRequest {
	s.ProjectId = &v
	return s
}

func (s *OfflineFactTableRequest) Validate() error {
	return dara.Validate(s)
}

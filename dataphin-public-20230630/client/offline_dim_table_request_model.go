// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineDimTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetModelId(v int64) *OfflineDimTableRequest
	GetModelId() *int64
	SetOfflineComment(v string) *OfflineDimTableRequest
	GetOfflineComment() *string
	SetOpTenantId(v int64) *OfflineDimTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *OfflineDimTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *OfflineDimTableRequest
	GetProjectId() *int64
}

type OfflineDimTableRequest struct {
	// Required. The ModelId of the dimension table. You can obtain this value from the DIM row in the response of the CreateDimTable or ListLogicalTables operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223396
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// Optional. The reason for taking the dimension table offline or the change description. The value can be up to 128 characters in length. If this parameter is not specified, an empty string is used.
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
	// Required. The positive integer ID of the target project. In Basic mode, the operation applies to the production environment. In Standard mode, the operation applies to the development environment. You do not need to specify the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s OfflineDimTableRequest) String() string {
	return dara.Prettify(s)
}

func (s OfflineDimTableRequest) GoString() string {
	return s.String()
}

func (s *OfflineDimTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *OfflineDimTableRequest) GetOfflineComment() *string {
	return s.OfflineComment
}

func (s *OfflineDimTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *OfflineDimTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *OfflineDimTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *OfflineDimTableRequest) SetModelId(v int64) *OfflineDimTableRequest {
	s.ModelId = &v
	return s
}

func (s *OfflineDimTableRequest) SetOfflineComment(v string) *OfflineDimTableRequest {
	s.OfflineComment = &v
	return s
}

func (s *OfflineDimTableRequest) SetOpTenantId(v int64) *OfflineDimTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *OfflineDimTableRequest) SetOpUserId(v string) *OfflineDimTableRequest {
	s.OpUserId = &v
	return s
}

func (s *OfflineDimTableRequest) SetProjectId(v int64) *OfflineDimTableRequest {
	s.ProjectId = &v
	return s
}

func (s *OfflineDimTableRequest) Validate() error {
	return dara.Validate(s)
}

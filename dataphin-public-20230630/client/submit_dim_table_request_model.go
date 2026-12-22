// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitDimTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetModelId(v int64) *SubmitDimTableRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *SubmitDimTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *SubmitDimTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *SubmitDimTableRequest
	GetProjectId() *int64
	SetSubmitComment(v string) *SubmitDimTableRequest
	GetSubmitComment() *string
}

type SubmitDimTableRequest struct {
	// Required. The ModelId of the dimension table. You can obtain this value from the DIM row returned by the CreateDimTable or ListLogicalTables operation.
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
	// Required. The positive integer ID of the target project. In Basic mode, the operation is performed in the production environment. In Standard mode, the operation is performed in the development environment. You do not need to specify the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Optional. The reason for submission or description of changes. The value can be up to 128 characters in length. If this parameter is omitted, an empty string is used.
	//
	// example:
	//
	// c21c3ac0a
	SubmitComment *string `json:"SubmitComment,omitempty" xml:"SubmitComment,omitempty"`
}

func (s SubmitDimTableRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitDimTableRequest) GoString() string {
	return s.String()
}

func (s *SubmitDimTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *SubmitDimTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *SubmitDimTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *SubmitDimTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *SubmitDimTableRequest) GetSubmitComment() *string {
	return s.SubmitComment
}

func (s *SubmitDimTableRequest) SetModelId(v int64) *SubmitDimTableRequest {
	s.ModelId = &v
	return s
}

func (s *SubmitDimTableRequest) SetOpTenantId(v int64) *SubmitDimTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *SubmitDimTableRequest) SetOpUserId(v string) *SubmitDimTableRequest {
	s.OpUserId = &v
	return s
}

func (s *SubmitDimTableRequest) SetProjectId(v int64) *SubmitDimTableRequest {
	s.ProjectId = &v
	return s
}

func (s *SubmitDimTableRequest) SetSubmitComment(v string) *SubmitDimTableRequest {
	s.SubmitComment = &v
	return s
}

func (s *SubmitDimTableRequest) Validate() error {
	return dara.Validate(s)
}

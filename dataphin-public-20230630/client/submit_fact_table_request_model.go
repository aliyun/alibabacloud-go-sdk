// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitFactTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetModelId(v int64) *SubmitFactTableRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *SubmitFactTableRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *SubmitFactTableRequest
	GetOpUserId() *string
	SetProjectId(v int64) *SubmitFactTableRequest
	GetProjectId() *int64
	SetSubmitComment(v string) *SubmitFactTableRequest
	GetSubmitComment() *string
}

type SubmitFactTableRequest struct {
	// Required. The model ID of the fact table. You can obtain this value from the FACT row returned by CreateFactTable or ListLogicalTables.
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
	// The operation user ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the target project. In Basic mode, operations apply to the production environment. In Standard mode, operations apply to the development environment. You do not need to specify Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Optional. The reason for submission or the change description. The value can be up to 128 characters in length. If this parameter is omitted, an empty string is used.
	//
	// example:
	//
	// c21c3ac0a
	SubmitComment *string `json:"SubmitComment,omitempty" xml:"SubmitComment,omitempty"`
}

func (s SubmitFactTableRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitFactTableRequest) GoString() string {
	return s.String()
}

func (s *SubmitFactTableRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *SubmitFactTableRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *SubmitFactTableRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *SubmitFactTableRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *SubmitFactTableRequest) GetSubmitComment() *string {
	return s.SubmitComment
}

func (s *SubmitFactTableRequest) SetModelId(v int64) *SubmitFactTableRequest {
	s.ModelId = &v
	return s
}

func (s *SubmitFactTableRequest) SetOpTenantId(v int64) *SubmitFactTableRequest {
	s.OpTenantId = &v
	return s
}

func (s *SubmitFactTableRequest) SetOpUserId(v string) *SubmitFactTableRequest {
	s.OpUserId = &v
	return s
}

func (s *SubmitFactTableRequest) SetProjectId(v int64) *SubmitFactTableRequest {
	s.ProjectId = &v
	return s
}

func (s *SubmitFactTableRequest) SetSubmitComment(v string) *SubmitFactTableRequest {
	s.SubmitComment = &v
	return s
}

func (s *SubmitFactTableRequest) Validate() error {
	return dara.Validate(s)
}

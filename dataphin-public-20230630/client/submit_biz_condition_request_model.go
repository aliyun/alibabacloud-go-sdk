// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitBizConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizConditionId(v int64) *SubmitBizConditionRequest
	GetBizConditionId() *int64
	SetOpTenantId(v int64) *SubmitBizConditionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *SubmitBizConditionRequest
	GetOpUserId() *string
	SetProjectId(v int64) *SubmitBizConditionRequest
	GetProjectId() *int64
	SetSubmitComment(v string) *SubmitBizConditionRequest
	GetSubmitComment() *string
}

type SubmitBizConditionRequest struct {
	// Required. The ID of the basic or composite business filter. You can obtain the ID from the creation result or by calling the ListBizCondition operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223532
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the destination project. In basic mode, the operation is performed in the production environment. In standard mode, the operation is performed in the development environment. You do not need to specify the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Optional. The reason for submission or description of changes. The value can be up to 128 characters in length. If this parameter is not specified, an empty string is used.
	//
	// example:
	//
	// c21c3ac0a
	SubmitComment *string `json:"SubmitComment,omitempty" xml:"SubmitComment,omitempty"`
}

func (s SubmitBizConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitBizConditionRequest) GoString() string {
	return s.String()
}

func (s *SubmitBizConditionRequest) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *SubmitBizConditionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *SubmitBizConditionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *SubmitBizConditionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *SubmitBizConditionRequest) GetSubmitComment() *string {
	return s.SubmitComment
}

func (s *SubmitBizConditionRequest) SetBizConditionId(v int64) *SubmitBizConditionRequest {
	s.BizConditionId = &v
	return s
}

func (s *SubmitBizConditionRequest) SetOpTenantId(v int64) *SubmitBizConditionRequest {
	s.OpTenantId = &v
	return s
}

func (s *SubmitBizConditionRequest) SetOpUserId(v string) *SubmitBizConditionRequest {
	s.OpUserId = &v
	return s
}

func (s *SubmitBizConditionRequest) SetProjectId(v int64) *SubmitBizConditionRequest {
	s.ProjectId = &v
	return s
}

func (s *SubmitBizConditionRequest) SetSubmitComment(v string) *SubmitBizConditionRequest {
	s.SubmitComment = &v
	return s
}

func (s *SubmitBizConditionRequest) Validate() error {
	return dara.Validate(s)
}

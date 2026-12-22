// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOfflineBizConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizConditionId(v int64) *OfflineBizConditionRequest
	GetBizConditionId() *int64
	SetOfflineComment(v string) *OfflineBizConditionRequest
	GetOfflineComment() *string
	SetOpTenantId(v int64) *OfflineBizConditionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *OfflineBizConditionRequest
	GetOpUserId() *string
	SetProjectId(v int64) *OfflineBizConditionRequest
	GetProjectId() *int64
}

type OfflineBizConditionRequest struct {
	// Required. The ID of the basic or composite business condition. You can obtain the ID from the creation result or by calling ListBizCondition.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223532
	BizConditionId *int64 `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty"`
	// Optional. The reason for taking the business condition offline or the change description. The value can be up to 128 characters in length. If this parameter is not specified, an empty string is used.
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
	// Required. The positive integer ID of the target project. In basic mode, this parameter specifies the production environment. In standard mode, this parameter specifies the development environment. You do not need to specify Env.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s OfflineBizConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s OfflineBizConditionRequest) GoString() string {
	return s.String()
}

func (s *OfflineBizConditionRequest) GetBizConditionId() *int64 {
	return s.BizConditionId
}

func (s *OfflineBizConditionRequest) GetOfflineComment() *string {
	return s.OfflineComment
}

func (s *OfflineBizConditionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *OfflineBizConditionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *OfflineBizConditionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *OfflineBizConditionRequest) SetBizConditionId(v int64) *OfflineBizConditionRequest {
	s.BizConditionId = &v
	return s
}

func (s *OfflineBizConditionRequest) SetOfflineComment(v string) *OfflineBizConditionRequest {
	s.OfflineComment = &v
	return s
}

func (s *OfflineBizConditionRequest) SetOpTenantId(v int64) *OfflineBizConditionRequest {
	s.OpTenantId = &v
	return s
}

func (s *OfflineBizConditionRequest) SetOpUserId(v string) *OfflineBizConditionRequest {
	s.OpUserId = &v
	return s
}

func (s *OfflineBizConditionRequest) SetProjectId(v int64) *OfflineBizConditionRequest {
	s.ProjectId = &v
	return s
}

func (s *OfflineBizConditionRequest) Validate() error {
	return dara.Validate(s)
}

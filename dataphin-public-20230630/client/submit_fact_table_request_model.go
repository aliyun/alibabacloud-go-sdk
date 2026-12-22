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
	// 必填，传事实表的 ModelId，可取自 CreateFactTable 或 ListLogicalTables 的 FACT 行。
	//
	// This parameter is required.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// 必填，操作所在的租户 ID。项目、业务板块及引用的模型必须属于该租户。后续查询和提交使用同一租户。
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// 选填，实际操作用户的 ID 字符串。操作后查询异步结果时，须保持操作用户一致。
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// 必填，传目标项目的正整数 ID。基础模式操作生产环境，标准模式操作开发环境，无需另传 Env。
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// 选填，提交原因或变更说明。最多 128 个字符，省略时使用空字符串。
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

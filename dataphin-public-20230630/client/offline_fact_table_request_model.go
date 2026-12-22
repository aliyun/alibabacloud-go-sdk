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
	// 必填，传事实表的 ModelId，可取自 CreateFactTable 或 ListLogicalTables 的 FACT 行。
	//
	// This parameter is required.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// 选填，下线原因或变更说明。最多 128 个字符，省略时使用空字符串。
	//
	// example:
	//
	// c21c3ac0a
	OfflineComment *string `json:"OfflineComment,omitempty" xml:"OfflineComment,omitempty"`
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

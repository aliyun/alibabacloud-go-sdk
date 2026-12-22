// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFactTableShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *UpdateFactTableShrinkRequest
	GetCommandShrink() *string
	SetModelId(v int64) *UpdateFactTableShrinkRequest
	GetModelId() *int64
	SetOpTenantId(v int64) *UpdateFactTableShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateFactTableShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *UpdateFactTableShrinkRequest
	GetProjectId() *int64
}

type UpdateFactTableShrinkRequest struct {
	// 必填，以 JSON 对象传入。至少填写一项要修改的内容，未传的字段保留原值。以下示例会替换全部上游依赖。示例 {"Schedule":{"UpstreamNodes":[{"NodeId":"node_123"}]}}。示例中的 ID、名称和表达式请替换为实际值。
	//
	// This parameter is required.
	CommandShrink *string `json:"Command,omitempty" xml:"Command,omitempty"`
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
}

func (s UpdateFactTableShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateFactTableShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateFactTableShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *UpdateFactTableShrinkRequest) GetModelId() *int64 {
	return s.ModelId
}

func (s *UpdateFactTableShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateFactTableShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateFactTableShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateFactTableShrinkRequest) SetCommandShrink(v string) *UpdateFactTableShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *UpdateFactTableShrinkRequest) SetModelId(v int64) *UpdateFactTableShrinkRequest {
	s.ModelId = &v
	return s
}

func (s *UpdateFactTableShrinkRequest) SetOpTenantId(v int64) *UpdateFactTableShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateFactTableShrinkRequest) SetOpUserId(v string) *UpdateFactTableShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateFactTableShrinkRequest) SetProjectId(v int64) *UpdateFactTableShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateFactTableShrinkRequest) Validate() error {
	return dara.Validate(s)
}

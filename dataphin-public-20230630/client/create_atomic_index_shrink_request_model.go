// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAtomicIndexShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *CreateAtomicIndexShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *CreateAtomicIndexShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateAtomicIndexShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateAtomicIndexShrinkRequest
	GetProjectId() *int64
}

type CreateAtomicIndexShrinkRequest struct {
	// 必填，以 JSON 对象传入。以下示例使用事件事实表。示例 {"Name":"pay_amount","DisplayName":"支付金额","BizEntityId":202,"DataType":"DOUBLE","Logics":[{"ModelId":301,"Expression":"SUM(amount)","IsAccSum":true}]}。示例中的 ID、名称和表达式请替换为实际值。
	//
	// This parameter is required.
	CommandShrink *string `json:"Command,omitempty" xml:"Command,omitempty"`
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

func (s CreateAtomicIndexShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAtomicIndexShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateAtomicIndexShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *CreateAtomicIndexShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateAtomicIndexShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateAtomicIndexShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateAtomicIndexShrinkRequest) SetCommandShrink(v string) *CreateAtomicIndexShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *CreateAtomicIndexShrinkRequest) SetOpTenantId(v int64) *CreateAtomicIndexShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateAtomicIndexShrinkRequest) SetOpUserId(v string) *CreateAtomicIndexShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateAtomicIndexShrinkRequest) SetProjectId(v int64) *CreateAtomicIndexShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateAtomicIndexShrinkRequest) Validate() error {
	return dara.Validate(s)
}

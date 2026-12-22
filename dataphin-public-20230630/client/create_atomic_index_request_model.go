// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAtomicIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v *CreateAtomicIndexRequestCommand) *CreateAtomicIndexRequest
	GetCommand() *CreateAtomicIndexRequestCommand
	SetOpTenantId(v int64) *CreateAtomicIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateAtomicIndexRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateAtomicIndexRequest
	GetProjectId() *int64
}

type CreateAtomicIndexRequest struct {
	// 必填，以 JSON 对象传入。以下示例使用事件事实表。示例 {"Name":"pay_amount","DisplayName":"支付金额","BizEntityId":202,"DataType":"DOUBLE","Logics":[{"ModelId":301,"Expression":"SUM(amount)","IsAccSum":true}]}。示例中的 ID、名称和表达式请替换为实际值。
	//
	// This parameter is required.
	Command *CreateAtomicIndexRequestCommand `json:"Command,omitempty" xml:"Command,omitempty" type:"Struct"`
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

func (s CreateAtomicIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAtomicIndexRequest) GoString() string {
	return s.String()
}

func (s *CreateAtomicIndexRequest) GetCommand() *CreateAtomicIndexRequestCommand {
	return s.Command
}

func (s *CreateAtomicIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateAtomicIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateAtomicIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateAtomicIndexRequest) SetCommand(v *CreateAtomicIndexRequestCommand) *CreateAtomicIndexRequest {
	s.Command = v
	return s
}

func (s *CreateAtomicIndexRequest) SetOpTenantId(v int64) *CreateAtomicIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateAtomicIndexRequest) SetOpUserId(v string) *CreateAtomicIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateAtomicIndexRequest) SetProjectId(v int64) *CreateAtomicIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateAtomicIndexRequest) Validate() error {
	if s.Command != nil {
		if err := s.Command.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAtomicIndexRequestCommand struct {
	// 必填，传当前业务板块中已上线的业务对象或业务活动 ID。选择业务对象时使用维度表，选择业务活动时使用事实表。
	//
	// This parameter is required.
	//
	// example:
	//
	// 223386
	BizEntityId *int64 `json:"BizEntityId,omitempty" xml:"BizEntityId,omitempty"`
	// 必填，指标结果的数据类型，例如 BIGINT 或 DOUBLE。须与计算结果和项目引擎相符。
	//
	// This parameter is required.
	//
	// example:
	//
	// BIGINT
	DataType *string `json:"DataType,omitempty" xml:"DataType,omitempty"`
	// 选填，填写业务含义。
	//
	// example:
	//
	// c21c3ac0aa
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// 必填，非空中文名，用于在产品界面展示和按名称检索。
	//
	// This parameter is required.
	//
	// example:
	//
	// 联调c21c3ac0aa
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// 必填，传非空数组。每个时效只配置一次。每项都须指定 IsAccSum，包括 false。
	//
	// This parameter is required.
	Logics []*CreateAtomicIndexRequestCommandLogics `json:"Logics,omitempty" xml:"Logics,omitempty" type:"Repeated"`
	// 选填，指标的业务口径说明，如“按订单实付金额统计，扣除退款”。不用于执行计算。
	//
	// example:
	//
	// 汇总联调金额
	MetricDefinition *string `json:"MetricDefinition,omitempty" xml:"MetricDefinition,omitempty"`
	// 必填，传完整英文名。请使用符合命名规范的唯一英文名，后续表达式引用时使用英文名。
	//
	// This parameter is required.
	//
	// example:
	//
	// c21c3ac0aa
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateAtomicIndexRequestCommand) String() string {
	return dara.Prettify(s)
}

func (s CreateAtomicIndexRequestCommand) GoString() string {
	return s.String()
}

func (s *CreateAtomicIndexRequestCommand) GetBizEntityId() *int64 {
	return s.BizEntityId
}

func (s *CreateAtomicIndexRequestCommand) GetDataType() *string {
	return s.DataType
}

func (s *CreateAtomicIndexRequestCommand) GetDescription() *string {
	return s.Description
}

func (s *CreateAtomicIndexRequestCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateAtomicIndexRequestCommand) GetLogics() []*CreateAtomicIndexRequestCommandLogics {
	return s.Logics
}

func (s *CreateAtomicIndexRequestCommand) GetMetricDefinition() *string {
	return s.MetricDefinition
}

func (s *CreateAtomicIndexRequestCommand) GetName() *string {
	return s.Name
}

func (s *CreateAtomicIndexRequestCommand) SetBizEntityId(v int64) *CreateAtomicIndexRequestCommand {
	s.BizEntityId = &v
	return s
}

func (s *CreateAtomicIndexRequestCommand) SetDataType(v string) *CreateAtomicIndexRequestCommand {
	s.DataType = &v
	return s
}

func (s *CreateAtomicIndexRequestCommand) SetDescription(v string) *CreateAtomicIndexRequestCommand {
	s.Description = &v
	return s
}

func (s *CreateAtomicIndexRequestCommand) SetDisplayName(v string) *CreateAtomicIndexRequestCommand {
	s.DisplayName = &v
	return s
}

func (s *CreateAtomicIndexRequestCommand) SetLogics(v []*CreateAtomicIndexRequestCommandLogics) *CreateAtomicIndexRequestCommand {
	s.Logics = v
	return s
}

func (s *CreateAtomicIndexRequestCommand) SetMetricDefinition(v string) *CreateAtomicIndexRequestCommand {
	s.MetricDefinition = &v
	return s
}

func (s *CreateAtomicIndexRequestCommand) SetName(v string) *CreateAtomicIndexRequestCommand {
	s.Name = &v
	return s
}

func (s *CreateAtomicIndexRequestCommand) Validate() error {
	if s.Logics != nil {
		for _, item := range s.Logics {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateAtomicIndexRequestCommandLogics struct {
	// 必填，传基于本项来源字段的计算表达式，如 SUM(amount)。不要传完整 SELECT 语句。
	//
	// This parameter is required.
	//
	// example:
	//
	// SUM(rpc_amount)
	Expression *string `json:"Expression,omitempty" xml:"Expression,omitempty"`
	// 每条计算逻辑必填，传布尔值 true 或 false，表示结果能否累加。不可用省略代替 false。
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	IsAccSum *bool `json:"IsAccSum,omitempty" xml:"IsAccSum,omitempty"`
	// 必填，业务对象选择其已关联的维度表，业务活动选择其已关联的事实表。传有查看权限的已提交逻辑表 ID。每种时效配置一条逻辑，不支持流式表。
	//
	// This parameter is required.
	//
	// example:
	//
	// 223390
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// 事件事实表可省略。流程事实表必填，传该表已提交的事件时间字段 ID。维度表和快照事实表必填，传统计周期标识字段 ID，并填写 TimeFormat。
	//
	// example:
	//
	// 223393
	TimeColumnId *int64 `json:"TimeColumnId,omitempty" xml:"TimeColumnId,omitempty"`
	// 维度表和快照事实表必填，写与 TimeColumnId 中数据一致的时间格式，如 yyyyMMdd。事件、流程事实表可省略。
	//
	// example:
	//
	// yyyy-MM-dd HH:mm:ss
	TimeFormat *string `json:"TimeFormat,omitempty" xml:"TimeFormat,omitempty"`
}

func (s CreateAtomicIndexRequestCommandLogics) String() string {
	return dara.Prettify(s)
}

func (s CreateAtomicIndexRequestCommandLogics) GoString() string {
	return s.String()
}

func (s *CreateAtomicIndexRequestCommandLogics) GetExpression() *string {
	return s.Expression
}

func (s *CreateAtomicIndexRequestCommandLogics) GetIsAccSum() *bool {
	return s.IsAccSum
}

func (s *CreateAtomicIndexRequestCommandLogics) GetModelId() *int64 {
	return s.ModelId
}

func (s *CreateAtomicIndexRequestCommandLogics) GetTimeColumnId() *int64 {
	return s.TimeColumnId
}

func (s *CreateAtomicIndexRequestCommandLogics) GetTimeFormat() *string {
	return s.TimeFormat
}

func (s *CreateAtomicIndexRequestCommandLogics) SetExpression(v string) *CreateAtomicIndexRequestCommandLogics {
	s.Expression = &v
	return s
}

func (s *CreateAtomicIndexRequestCommandLogics) SetIsAccSum(v bool) *CreateAtomicIndexRequestCommandLogics {
	s.IsAccSum = &v
	return s
}

func (s *CreateAtomicIndexRequestCommandLogics) SetModelId(v int64) *CreateAtomicIndexRequestCommandLogics {
	s.ModelId = &v
	return s
}

func (s *CreateAtomicIndexRequestCommandLogics) SetTimeColumnId(v int64) *CreateAtomicIndexRequestCommandLogics {
	s.TimeColumnId = &v
	return s
}

func (s *CreateAtomicIndexRequestCommandLogics) SetTimeFormat(v string) *CreateAtomicIndexRequestCommandLogics {
	s.TimeFormat = &v
	return s
}

func (s *CreateAtomicIndexRequestCommandLogics) Validate() error {
	return dara.Validate(s)
}

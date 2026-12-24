// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHook interface {
	dara.Model
	String() string
	GoString() string
	SetDebug(v bool) *Hook
	GetDebug() *bool
	SetDescription(v string) *Hook
	GetDescription() *string
	SetEnable(v bool) *Hook
	GetEnable() *bool
	SetEvent(v string) *Hook
	GetEvent() *string
	SetExecution(v *HookExecution) *Hook
	GetExecution() *HookExecution
	SetInvisible(v bool) *Hook
	GetInvisible() *bool
	SetMatch(v []*string) *Hook
	GetMatch() []*string
	SetName(v string) *Hook
	GetName() *string
	SetSchemaVersion(v string) *Hook
	GetSchemaVersion() *string
	SetScope(v string) *Hook
	GetScope() *string
}

type Hook struct {
	// example:
	//
	// false
	Debug *bool `json:"debug,omitempty" xml:"debug,omitempty"`
	// example:
	//
	// 检查工具调用中的命令是否安全。
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// 仅为 true 时执行；未配置时不启用。
	//
	// example:
	//
	// true
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// 每个 Hook 仅处理一个事件。
	//
	// example:
	//
	// ToolStart
	Event *string `json:"event,omitempty" xml:"event,omitempty"`
	// 配置该 Hook 的同步执行、总超时、重试次数和非法返回值处理策略。
	Execution *HookExecution `json:"execution,omitempty" xml:"execution,omitempty" type:"Struct"`
	// 为 true 时，Hook 调用事件不发送给前端，无论是否开启 debug。
	//
	// example:
	//
	// false
	Invisible *bool `json:"invisible,omitempty" xml:"invisible,omitempty"`
	// 仅 ToolStart、ToolEnd 按实际工具名称精确匹配，支持 Read、Write、Bash、Edit 等工具名称，不支持通配符；空数组不限制工具，其他事件忽略此字段。
	//
	// example:
	//
	// ["Read","Write","Bash","Edit"]
	Match []*string `json:"match,omitempty" xml:"match,omitempty" type:"Repeated"`
	// 仅允许数字、英文字母、下划线和连字符，不能为空；同名 Hook 仍按列表顺序独立执行。
	//
	// example:
	//
	// command-guard
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// example:
	//
	// v1
	SchemaVersion *string `json:"schemaVersion,omitempty" xml:"schemaVersion,omitempty"`
	// all 表示 Chat 和 Mission；chat 或 mission 表示仅对应场景生效。
	//
	// example:
	//
	// all
	Scope *string `json:"scope,omitempty" xml:"scope,omitempty"`
}

func (s Hook) String() string {
	return dara.Prettify(s)
}

func (s Hook) GoString() string {
	return s.String()
}

func (s *Hook) GetDebug() *bool {
	return s.Debug
}

func (s *Hook) GetDescription() *string {
	return s.Description
}

func (s *Hook) GetEnable() *bool {
	return s.Enable
}

func (s *Hook) GetEvent() *string {
	return s.Event
}

func (s *Hook) GetExecution() *HookExecution {
	return s.Execution
}

func (s *Hook) GetInvisible() *bool {
	return s.Invisible
}

func (s *Hook) GetMatch() []*string {
	return s.Match
}

func (s *Hook) GetName() *string {
	return s.Name
}

func (s *Hook) GetSchemaVersion() *string {
	return s.SchemaVersion
}

func (s *Hook) GetScope() *string {
	return s.Scope
}

func (s *Hook) SetDebug(v bool) *Hook {
	s.Debug = &v
	return s
}

func (s *Hook) SetDescription(v string) *Hook {
	s.Description = &v
	return s
}

func (s *Hook) SetEnable(v bool) *Hook {
	s.Enable = &v
	return s
}

func (s *Hook) SetEvent(v string) *Hook {
	s.Event = &v
	return s
}

func (s *Hook) SetExecution(v *HookExecution) *Hook {
	s.Execution = v
	return s
}

func (s *Hook) SetInvisible(v bool) *Hook {
	s.Invisible = &v
	return s
}

func (s *Hook) SetMatch(v []*string) *Hook {
	s.Match = v
	return s
}

func (s *Hook) SetName(v string) *Hook {
	s.Name = &v
	return s
}

func (s *Hook) SetSchemaVersion(v string) *Hook {
	s.SchemaVersion = &v
	return s
}

func (s *Hook) SetScope(v string) *Hook {
	s.Scope = &v
	return s
}

func (s *Hook) Validate() error {
	if s.Execution != nil {
		if err := s.Execution.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type HookExecution struct {
	// 重试后 Handler 返回值仍不合法时，按 allow 或 reject 处理。
	//
	// example:
	//
	// allow
	FailResult *string `json:"failResult,omitempty" xml:"failResult,omitempty"`
	// prompt 类型为提示词，bash 类型为 Bash 脚本，python3 类型为 Python 3 脚本，hint 类型为直接追加到上下文的文本；这四种类型必须提供非空 UTF-8 文本。
	//
	// example:
	//
	// 检查当前工具调用是否安全。
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty"`
	// 失败后的额外尝试次数，取值范围为 0–3 次。
	//
	// example:
	//
	// 0
	MaxRetry *int64 `json:"maxRetry,omitempty" xml:"maxRetry,omitempty"`
	// 超时范围为 1–30 秒，该 Hook 的全部尝试与等待共用此超时。
	//
	// example:
	//
	// 10
	TimeoutSeconds *int64 `json:"timeoutSeconds,omitempty" xml:"timeoutSeconds,omitempty"`
	// 仅支持 prompt、bash、python3 和 hint。
	//
	// example:
	//
	// prompt
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s HookExecution) String() string {
	return dara.Prettify(s)
}

func (s HookExecution) GoString() string {
	return s.String()
}

func (s *HookExecution) GetFailResult() *string {
	return s.FailResult
}

func (s *HookExecution) GetInstruction() *string {
	return s.Instruction
}

func (s *HookExecution) GetMaxRetry() *int64 {
	return s.MaxRetry
}

func (s *HookExecution) GetTimeoutSeconds() *int64 {
	return s.TimeoutSeconds
}

func (s *HookExecution) GetType() *string {
	return s.Type
}

func (s *HookExecution) SetFailResult(v string) *HookExecution {
	s.FailResult = &v
	return s
}

func (s *HookExecution) SetInstruction(v string) *HookExecution {
	s.Instruction = &v
	return s
}

func (s *HookExecution) SetMaxRetry(v int64) *HookExecution {
	s.MaxRetry = &v
	return s
}

func (s *HookExecution) SetTimeoutSeconds(v int64) *HookExecution {
	s.TimeoutSeconds = &v
	return s
}

func (s *HookExecution) SetType(v string) *HookExecution {
	s.Type = &v
	return s
}

func (s *HookExecution) Validate() error {
	return dara.Validate(s)
}

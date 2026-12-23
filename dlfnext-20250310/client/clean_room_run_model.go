// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomRun interface {
	dara.Model
	String() string
	GoString() string
	SetAnalysisName(v string) *CleanRoomRun
	GetAnalysisName() *string
	SetAssets(v []*CleanRoomRunAsset) *CleanRoomRun
	GetAssets() []*CleanRoomRunAsset
	SetCleanRoomId(v string) *CleanRoomRun
	GetCleanRoomId() *string
	SetContentSha256(v string) *CleanRoomRun
	GetContentSha256() *string
	SetCreatedAt(v int64) *CleanRoomRun
	GetCreatedAt() *int64
	SetErrorMessage(v string) *CleanRoomRun
	GetErrorMessage() *string
	SetFinishedAt(v int64) *CleanRoomRun
	GetFinishedAt() *int64
	SetOutputs(v []*CleanRoomRunOutput) *CleanRoomRun
	GetOutputs() []*CleanRoomRunOutput
	SetParameters(v map[string]*string) *CleanRoomRun
	GetParameters() map[string]*string
	SetRevision(v int32) *CleanRoomRun
	GetRevision() *int32
	SetRunId(v string) *CleanRoomRun
	GetRunId() *string
	SetRunnerAlias(v string) *CleanRoomRun
	GetRunnerAlias() *string
	SetRuntimeType(v string) *CleanRoomRun
	GetRuntimeType() *string
	SetStartedAt(v int64) *CleanRoomRun
	GetStartedAt() *int64
	SetStatus(v string) *CleanRoomRun
	GetStatus() *string
}

type CleanRoomRun struct {
	// 本次运行所执行的分析名称。
	//
	// example:
	//
	// daily_overlap_stats
	AnalysisName *string `json:"analysisName,omitempty" xml:"analysisName,omitempty"`
	// 启动运行时冻结的各引用资产版本与 Paimon Snapshot ID，仅 GetCleanRoomRun 返回。
	Assets []*CleanRoomRunAsset `json:"assets,omitempty" xml:"assets,omitempty" type:"Repeated"`
	// 本次运行所属 Clean Room 的 ID。
	//
	// example:
	//
	// cr-123e4567-e89b-12d3-a456-426614174000
	CleanRoomId *string `json:"cleanRoomId,omitempty" xml:"cleanRoomId,omitempty"`
	// 本次运行冻结的分析代码 64 位小写十六进制 SHA-256 校验值。
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	ContentSha256 *string `json:"contentSha256,omitempty" xml:"contentSha256,omitempty"`
	// 运行记录提交时间，Unix 毫秒时间戳。
	//
	// example:
	//
	// 1735689600000
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// 运行失败时的脱敏错误摘要（最长 2048 个字符），运行未失败时为空。
	//
	// example:
	//
	// Output table overlap_summary exceeded maxRows limit 10000.
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// 运行进入终态（SUCCEEDED 或 FAILED）的时间，Unix 毫秒时间戳，未结束时为空。
	//
	// example:
	//
	// 1735689720000
	FinishedAt *int64 `json:"finishedAt,omitempty" xml:"finishedAt,omitempty"`
	// 本次运行产生的输出表状态与交付信息，仅 GetCleanRoomRun 返回。
	Outputs []*CleanRoomRunOutput `json:"outputs,omitempty" xml:"outputs,omitempty" type:"Repeated"`
	// 本次运行解析生效的参数键值映射（包含显式传入值及补齐的默认值）。
	Parameters map[string]*string `json:"parameters,omitempty" xml:"parameters,omitempty"`
	// 本次运行所执行的已批准分析版本号。
	//
	// example:
	//
	// 1
	Revision *int32 `json:"revision,omitempty" xml:"revision,omitempty"`
	// 运行唯一标识，由服务端生成，格式为 crr- 加 UUID。
	//
	// example:
	//
	// crr-123e4567-e89b-12d3-a456-426614174000
	RunId *string `json:"runId,omitempty" xml:"runId,omitempty"`
	// 发起本次运行的参与方别名。
	//
	// example:
	//
	// partner_a
	RunnerAlias *string `json:"runnerAlias,omitempty" xml:"runnerAlias,omitempty"`
	// 本次运行使用的计算运行时类型，当前取值：MANAGED_SANDBOX。
	//
	// example:
	//
	// MANAGED_SANDBOX
	RuntimeType *string `json:"runtimeType,omitempty" xml:"runtimeType,omitempty"`
	// 运行时开始执行作业的时间，Unix 毫秒时间戳，尚未开始时为空。
	//
	// example:
	//
	// 1735689615000
	StartedAt *int64 `json:"startedAt,omitempty" xml:"startedAt,omitempty"`
	// 当前执行状态，取值：PENDING（待调度）、DISPATCHING（派发中）、RUNNING（运行中）、SUCCEEDED（成功）、FAILED（失败）。
	//
	// example:
	//
	// SUCCEEDED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s CleanRoomRun) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomRun) GoString() string {
	return s.String()
}

func (s *CleanRoomRun) GetAnalysisName() *string {
	return s.AnalysisName
}

func (s *CleanRoomRun) GetAssets() []*CleanRoomRunAsset {
	return s.Assets
}

func (s *CleanRoomRun) GetCleanRoomId() *string {
	return s.CleanRoomId
}

func (s *CleanRoomRun) GetContentSha256() *string {
	return s.ContentSha256
}

func (s *CleanRoomRun) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *CleanRoomRun) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *CleanRoomRun) GetFinishedAt() *int64 {
	return s.FinishedAt
}

func (s *CleanRoomRun) GetOutputs() []*CleanRoomRunOutput {
	return s.Outputs
}

func (s *CleanRoomRun) GetParameters() map[string]*string {
	return s.Parameters
}

func (s *CleanRoomRun) GetRevision() *int32 {
	return s.Revision
}

func (s *CleanRoomRun) GetRunId() *string {
	return s.RunId
}

func (s *CleanRoomRun) GetRunnerAlias() *string {
	return s.RunnerAlias
}

func (s *CleanRoomRun) GetRuntimeType() *string {
	return s.RuntimeType
}

func (s *CleanRoomRun) GetStartedAt() *int64 {
	return s.StartedAt
}

func (s *CleanRoomRun) GetStatus() *string {
	return s.Status
}

func (s *CleanRoomRun) SetAnalysisName(v string) *CleanRoomRun {
	s.AnalysisName = &v
	return s
}

func (s *CleanRoomRun) SetAssets(v []*CleanRoomRunAsset) *CleanRoomRun {
	s.Assets = v
	return s
}

func (s *CleanRoomRun) SetCleanRoomId(v string) *CleanRoomRun {
	s.CleanRoomId = &v
	return s
}

func (s *CleanRoomRun) SetContentSha256(v string) *CleanRoomRun {
	s.ContentSha256 = &v
	return s
}

func (s *CleanRoomRun) SetCreatedAt(v int64) *CleanRoomRun {
	s.CreatedAt = &v
	return s
}

func (s *CleanRoomRun) SetErrorMessage(v string) *CleanRoomRun {
	s.ErrorMessage = &v
	return s
}

func (s *CleanRoomRun) SetFinishedAt(v int64) *CleanRoomRun {
	s.FinishedAt = &v
	return s
}

func (s *CleanRoomRun) SetOutputs(v []*CleanRoomRunOutput) *CleanRoomRun {
	s.Outputs = v
	return s
}

func (s *CleanRoomRun) SetParameters(v map[string]*string) *CleanRoomRun {
	s.Parameters = v
	return s
}

func (s *CleanRoomRun) SetRevision(v int32) *CleanRoomRun {
	s.Revision = &v
	return s
}

func (s *CleanRoomRun) SetRunId(v string) *CleanRoomRun {
	s.RunId = &v
	return s
}

func (s *CleanRoomRun) SetRunnerAlias(v string) *CleanRoomRun {
	s.RunnerAlias = &v
	return s
}

func (s *CleanRoomRun) SetRuntimeType(v string) *CleanRoomRun {
	s.RuntimeType = &v
	return s
}

func (s *CleanRoomRun) SetStartedAt(v int64) *CleanRoomRun {
	s.StartedAt = &v
	return s
}

func (s *CleanRoomRun) SetStatus(v string) *CleanRoomRun {
	s.Status = &v
	return s
}

func (s *CleanRoomRun) Validate() error {
	if s.Assets != nil {
		for _, item := range s.Assets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Outputs != nil {
		for _, item := range s.Outputs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iWorkspaceGroupMetricTarget interface {
	dara.Model
	String() string
	GoString() string
	SetAttempts(v int32) *WorkspaceGroupMetricTarget
	GetAttempts() *int32
	SetConfigurationVersion(v int64) *WorkspaceGroupMetricTarget
	GetConfigurationVersion() *int64
	SetErrorType(v string) *WorkspaceGroupMetricTarget
	GetErrorType() *string
	SetInstanceId(v string) *WorkspaceGroupMetricTarget
	GetInstanceId() *string
	SetLastSuccessfulSampleAt(v string) *WorkspaceGroupMetricTarget
	GetLastSuccessfulSampleAt() *string
	SetObservedAt(v string) *WorkspaceGroupMetricTarget
	GetObservedAt() *string
	SetPhase(v string) *WorkspaceGroupMetricTarget
	GetPhase() *string
	SetRegionId(v string) *WorkspaceGroupMetricTarget
	GetRegionId() *string
	SetRetiring(v bool) *WorkspaceGroupMetricTarget
	GetRetiring() *bool
	SetUpdatedAt(v string) *WorkspaceGroupMetricTarget
	GetUpdatedAt() *string
}

type WorkspaceGroupMetricTarget struct {
	// 当前批次实际发送尝试次数。
	Attempts *int32 `json:"attempts,omitempty" xml:"attempts,omitempty"`
	// 本目标计划对应的通知版本，可能尚未追上最新版本。
	ConfigurationVersion *int64 `json:"configurationVersion,omitempty" xml:"configurationVersion,omitempty"`
	// 安全的错误分类，不返回原始异常或凭证。
	ErrorType *string `json:"errorType,omitempty" xml:"errorType,omitempty"`
	// 授权后的 Prometheus 实例 ID。
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// 完整计划所有批次确认后记录的采样时间，不保证查询已可见。
	LastSuccessfulSampleAt *string `json:"lastSuccessfulSampleAt,omitempty" xml:"lastSuccessfulSampleAt,omitempty"`
	// UTC ISO 8601 时间；不是重试发送时间。
	ObservedAt *string `json:"observedAt,omitempty" xml:"observedAt,omitempty"`
	// READY、REPLACING、SENDING、UNKNOWN、BLOCKED、IDLE、RETIRED 或 UNRECOGNIZED；IDLE 不表示最新规则已全部输出。
	Phase *string `json:"phase,omitempty" xml:"phase,omitempty"`
	// 授权后的 Prometheus 目标地域。
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// 是否为已移除目标执行清理。
	Retiring *bool `json:"retiring,omitempty" xml:"retiring,omitempty"`
	// UTC ISO 8601 时间。
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s WorkspaceGroupMetricTarget) String() string {
	return dara.Prettify(s)
}

func (s WorkspaceGroupMetricTarget) GoString() string {
	return s.String()
}

func (s *WorkspaceGroupMetricTarget) GetAttempts() *int32 {
	return s.Attempts
}

func (s *WorkspaceGroupMetricTarget) GetConfigurationVersion() *int64 {
	return s.ConfigurationVersion
}

func (s *WorkspaceGroupMetricTarget) GetErrorType() *string {
	return s.ErrorType
}

func (s *WorkspaceGroupMetricTarget) GetInstanceId() *string {
	return s.InstanceId
}

func (s *WorkspaceGroupMetricTarget) GetLastSuccessfulSampleAt() *string {
	return s.LastSuccessfulSampleAt
}

func (s *WorkspaceGroupMetricTarget) GetObservedAt() *string {
	return s.ObservedAt
}

func (s *WorkspaceGroupMetricTarget) GetPhase() *string {
	return s.Phase
}

func (s *WorkspaceGroupMetricTarget) GetRegionId() *string {
	return s.RegionId
}

func (s *WorkspaceGroupMetricTarget) GetRetiring() *bool {
	return s.Retiring
}

func (s *WorkspaceGroupMetricTarget) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *WorkspaceGroupMetricTarget) SetAttempts(v int32) *WorkspaceGroupMetricTarget {
	s.Attempts = &v
	return s
}

func (s *WorkspaceGroupMetricTarget) SetConfigurationVersion(v int64) *WorkspaceGroupMetricTarget {
	s.ConfigurationVersion = &v
	return s
}

func (s *WorkspaceGroupMetricTarget) SetErrorType(v string) *WorkspaceGroupMetricTarget {
	s.ErrorType = &v
	return s
}

func (s *WorkspaceGroupMetricTarget) SetInstanceId(v string) *WorkspaceGroupMetricTarget {
	s.InstanceId = &v
	return s
}

func (s *WorkspaceGroupMetricTarget) SetLastSuccessfulSampleAt(v string) *WorkspaceGroupMetricTarget {
	s.LastSuccessfulSampleAt = &v
	return s
}

func (s *WorkspaceGroupMetricTarget) SetObservedAt(v string) *WorkspaceGroupMetricTarget {
	s.ObservedAt = &v
	return s
}

func (s *WorkspaceGroupMetricTarget) SetPhase(v string) *WorkspaceGroupMetricTarget {
	s.Phase = &v
	return s
}

func (s *WorkspaceGroupMetricTarget) SetRegionId(v string) *WorkspaceGroupMetricTarget {
	s.RegionId = &v
	return s
}

func (s *WorkspaceGroupMetricTarget) SetRetiring(v bool) *WorkspaceGroupMetricTarget {
	s.Retiring = &v
	return s
}

func (s *WorkspaceGroupMetricTarget) SetUpdatedAt(v string) *WorkspaceGroupMetricTarget {
	s.UpdatedAt = &v
	return s
}

func (s *WorkspaceGroupMetricTarget) Validate() error {
	return dara.Validate(s)
}

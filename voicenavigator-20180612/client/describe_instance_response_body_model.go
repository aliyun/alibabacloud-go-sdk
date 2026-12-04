// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAbilityType(v string) *DescribeInstanceResponseBody
	GetAbilityType() *string
	SetApplicableOperations(v []*string) *DescribeInstanceResponseBody
	GetApplicableOperations() []*string
	SetConcurrency(v int64) *DescribeInstanceResponseBody
	GetConcurrency() *int64
	SetDescription(v string) *DescribeInstanceResponseBody
	GetDescription() *string
	SetInstanceId(v string) *DescribeInstanceResponseBody
	GetInstanceId() *string
	SetMaxAvailableConcurrency(v int64) *DescribeInstanceResponseBody
	GetMaxAvailableConcurrency() *int64
	SetModifyTime(v int64) *DescribeInstanceResponseBody
	GetModifyTime() *int64
	SetModifyUserName(v string) *DescribeInstanceResponseBody
	GetModifyUserName() *string
	SetName(v string) *DescribeInstanceResponseBody
	GetName() *string
	SetNluServiceParamsJson(v string) *DescribeInstanceResponseBody
	GetNluServiceParamsJson() *string
	SetRequestId(v string) *DescribeInstanceResponseBody
	GetRequestId() *string
	SetSharedConcurrencyEnabled(v bool) *DescribeInstanceResponseBody
	GetSharedConcurrencyEnabled() *bool
	SetSharedHybridConcurrencyEnabled(v bool) *DescribeInstanceResponseBody
	GetSharedHybridConcurrencyEnabled() *bool
	SetStatus(v string) *DescribeInstanceResponseBody
	GetStatus() *string
	SetUnionInstanceId(v string) *DescribeInstanceResponseBody
	GetUnionInstanceId() *string
	SetUnionSource(v string) *DescribeInstanceResponseBody
	GetUnionSource() *string
}

type DescribeInstanceResponseBody struct {
	// The capability type of the instance.<br>Valid values:<br>- DEFAULT: All capabilities.<br>- VOICE_ONLY: Voice capabilities only, excluding dialog intervention.
	//
	// example:
	//
	// VOICE_ONLY
	AbilityType *string `json:"AbilityType,omitempty" xml:"AbilityType,omitempty"`
	// The list of applicable operations.
	ApplicableOperations []*string `json:"ApplicableOperations,omitempty" xml:"ApplicableOperations,omitempty" type:"Repeated"`
	// The instance concurrency.
	//
	// example:
	//
	// 10
	Concurrency *int64 `json:"Concurrency,omitempty" xml:"Concurrency,omitempty"`
	// The description.
	//
	// example:
	//
	// Description of the navigation test instance
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// cd6fc91bc13445c2af7f2e3e31418520
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The configured concurrency upper limit of the navigation instance. This value equals the sum of the guaranteed concurrency, valid subscribed shared concurrency, and valid hybrid shared concurrency, and does not represent the real-time remaining concurrency. A value of -1 is returned when the parent concurrency configuration is insufficient to cover the configured guaranteed concurrency.
	//
	// example:
	//
	// 20
	MaxAvailableConcurrency *int64 `json:"MaxAvailableConcurrency,omitempty" xml:"MaxAvailableConcurrency,omitempty"`
	// The update time.
	//
	// example:
	//
	// 1683216000000
	ModifyTime *int64 `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The updater.
	//
	// example:
	//
	// 2508711*******
	ModifyUserName *string `json:"ModifyUserName,omitempty" xml:"ModifyUserName,omitempty"`
	// The instance name.
	//
	// example:
	//
	// Navigation test instance
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The natural language understanding (NLU) service parameters, represented as a JSON object string. The specific content corresponds to the service type used.
	//
	// example:
	//
	// {"agentId":"3041140","agentLlm":"true","isCCCAgent":"false","agentKey":"cc57558e0186d57c3911fd9c6d67effd"}
	NluServiceParamsJson *string `json:"NluServiceParamsJson,omitempty" xml:"NluServiceParamsJson,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 790B5EA3-D251-1666-B1E0-4D1F4B33A592
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Specifies whether the navigation instance is allowed to use the subscribed shared concurrency of the associated Cloud Call Center instance. Valid values: true: Allowed. false: Not allowed.
	//
	// example:
	//
	// true
	SharedConcurrencyEnabled *bool `json:"SharedConcurrencyEnabled,omitempty" xml:"SharedConcurrencyEnabled,omitempty"`
	// Specifies whether the navigation instance is allowed to use hybrid billing shared concurrency. A value of true is returned only when the tenant uses the hybrid billing mode and both the associated Cloud Call Center instance and the navigation instance have hybrid sharing enabled. Otherwise, false is returned.
	//
	// example:
	//
	// false
	SharedHybridConcurrencyEnabled *bool `json:"SharedHybridConcurrencyEnabled,omitempty" xml:"SharedHybridConcurrencyEnabled,omitempty"`
	// The status.
	//
	// example:
	//
	// Published
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the associated source instance.
	//
	// example:
	//
	// demo-llm-test
	UnionInstanceId *string `json:"UnionInstanceId,omitempty" xml:"UnionInstanceId,omitempty"`
	// The source of the associated instance.
	//
	// example:
	//
	// CCC
	UnionSource *string `json:"UnionSource,omitempty" xml:"UnionSource,omitempty"`
}

func (s DescribeInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeInstanceResponseBody) GetAbilityType() *string {
	return s.AbilityType
}

func (s *DescribeInstanceResponseBody) GetApplicableOperations() []*string {
	return s.ApplicableOperations
}

func (s *DescribeInstanceResponseBody) GetConcurrency() *int64 {
	return s.Concurrency
}

func (s *DescribeInstanceResponseBody) GetDescription() *string {
	return s.Description
}

func (s *DescribeInstanceResponseBody) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeInstanceResponseBody) GetMaxAvailableConcurrency() *int64 {
	return s.MaxAvailableConcurrency
}

func (s *DescribeInstanceResponseBody) GetModifyTime() *int64 {
	return s.ModifyTime
}

func (s *DescribeInstanceResponseBody) GetModifyUserName() *string {
	return s.ModifyUserName
}

func (s *DescribeInstanceResponseBody) GetName() *string {
	return s.Name
}

func (s *DescribeInstanceResponseBody) GetNluServiceParamsJson() *string {
	return s.NluServiceParamsJson
}

func (s *DescribeInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeInstanceResponseBody) GetSharedConcurrencyEnabled() *bool {
	return s.SharedConcurrencyEnabled
}

func (s *DescribeInstanceResponseBody) GetSharedHybridConcurrencyEnabled() *bool {
	return s.SharedHybridConcurrencyEnabled
}

func (s *DescribeInstanceResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DescribeInstanceResponseBody) GetUnionInstanceId() *string {
	return s.UnionInstanceId
}

func (s *DescribeInstanceResponseBody) GetUnionSource() *string {
	return s.UnionSource
}

func (s *DescribeInstanceResponseBody) SetAbilityType(v string) *DescribeInstanceResponseBody {
	s.AbilityType = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetApplicableOperations(v []*string) *DescribeInstanceResponseBody {
	s.ApplicableOperations = v
	return s
}

func (s *DescribeInstanceResponseBody) SetConcurrency(v int64) *DescribeInstanceResponseBody {
	s.Concurrency = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetDescription(v string) *DescribeInstanceResponseBody {
	s.Description = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetInstanceId(v string) *DescribeInstanceResponseBody {
	s.InstanceId = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetMaxAvailableConcurrency(v int64) *DescribeInstanceResponseBody {
	s.MaxAvailableConcurrency = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetModifyTime(v int64) *DescribeInstanceResponseBody {
	s.ModifyTime = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetModifyUserName(v string) *DescribeInstanceResponseBody {
	s.ModifyUserName = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetName(v string) *DescribeInstanceResponseBody {
	s.Name = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetNluServiceParamsJson(v string) *DescribeInstanceResponseBody {
	s.NluServiceParamsJson = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetRequestId(v string) *DescribeInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetSharedConcurrencyEnabled(v bool) *DescribeInstanceResponseBody {
	s.SharedConcurrencyEnabled = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetSharedHybridConcurrencyEnabled(v bool) *DescribeInstanceResponseBody {
	s.SharedHybridConcurrencyEnabled = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetStatus(v string) *DescribeInstanceResponseBody {
	s.Status = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetUnionInstanceId(v string) *DescribeInstanceResponseBody {
	s.UnionInstanceId = &v
	return s
}

func (s *DescribeInstanceResponseBody) SetUnionSource(v string) *DescribeInstanceResponseBody {
	s.UnionSource = &v
	return s
}

func (s *DescribeInstanceResponseBody) Validate() error {
	return dara.Validate(s)
}

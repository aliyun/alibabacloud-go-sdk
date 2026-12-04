// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListInstancesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetInstances(v []*ListInstancesResponseBodyInstances) *ListInstancesResponseBody
	GetInstances() []*ListInstancesResponseBodyInstances
	SetPageNumber(v int32) *ListInstancesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListInstancesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListInstancesResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListInstancesResponseBody
	GetTotalCount() *int32
}

type ListInstancesResponseBody struct {
	// The array of instances.
	Instances []*ListInstancesResponseBodyInstances `json:"Instances,omitempty" xml:"Instances,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 2
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A8AED3C8-F57B-5D71-9A34-4A170287533F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListInstancesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBody) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBody) GetInstances() []*ListInstancesResponseBodyInstances {
	return s.Instances
}

func (s *ListInstancesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListInstancesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListInstancesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListInstancesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListInstancesResponseBody) SetInstances(v []*ListInstancesResponseBodyInstances) *ListInstancesResponseBody {
	s.Instances = v
	return s
}

func (s *ListInstancesResponseBody) SetPageNumber(v int32) *ListInstancesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListInstancesResponseBody) SetPageSize(v int32) *ListInstancesResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListInstancesResponseBody) SetRequestId(v string) *ListInstancesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListInstancesResponseBody) SetTotalCount(v int32) *ListInstancesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListInstancesResponseBody) Validate() error {
	if s.Instances != nil {
		for _, item := range s.Instances {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListInstancesResponseBodyInstances struct {
	// The list of available operations for the instance.
	ApplicableOperations []*string `json:"ApplicableOperations,omitempty" xml:"ApplicableOperations,omitempty" type:"Repeated"`
	// The concurrency.
	//
	// example:
	//
	// 10
	Concurrency *int64 `json:"Concurrency,omitempty" xml:"Concurrency,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 1658202465000
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description.
	//
	// example:
	//
	// Test instance
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// dc437bba-5a25-4bbc-b4c2-f268864bebb5
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The configured concurrency upper limit for the navigation instance. The value equals the sum of the guaranteed concurrency, valid subscribed shared concurrency, and valid hybrid shared concurrency. This value does not represent the real-time remaining concurrency. If the upper-level concurrency configuration is insufficient to cover the configured guaranteed concurrency, this parameter returns -1.
	//
	// example:
	//
	// 20
	MaxAvailableConcurrency *int64 `json:"MaxAvailableConcurrency,omitempty" xml:"MaxAvailableConcurrency,omitempty"`
	// The update time.
	//
	// example:
	//
	// 1582266750353
	ModifyTime *int64 `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The operator.
	//
	// example:
	//
	// Zhang San
	ModifyUserName *string `json:"ModifyUserName,omitempty" xml:"ModifyUserName,omitempty"`
	// The name.
	//
	// example:
	//
	// Test instance
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The JSON string of large language model service parameters.
	//
	// example:
	//
	// {"agentId":"1213503","isCCCAgent":"true","agentKey":"107e04a7519243eb83c9b549ea3b6829_p_ccc_public"}
	NluServiceParamsJson *string `json:"NluServiceParamsJson,omitempty" xml:"NluServiceParamsJson,omitempty"`
	// The list of inbound numbers.
	Numbers []*string `json:"Numbers,omitempty" xml:"Numbers,omitempty" type:"Repeated"`
	// Specifies whether the navigation instance is allowed to use the subscribed shared concurrency of the associated Cloud Call Center instance. A value of true indicates that the navigation instance is allowed to use the shared concurrency. A value of false indicates that the navigation instance does not use the shared concurrency.
	//
	// example:
	//
	// true
	SharedConcurrencyEnabled *bool `json:"SharedConcurrencyEnabled,omitempty" xml:"SharedConcurrencyEnabled,omitempty"`
	// Specifies whether the navigation instance is allowed to use the hybrid billing shared concurrency. This parameter returns true only when the tenant uses the hybrid billing mode and both the associated Cloud Call Center instance and the navigation instance have hybrid sharing enabled. Otherwise, this parameter returns false.
	//
	// example:
	//
	// false
	SharedHybridConcurrencyEnabled *bool `json:"SharedHybridConcurrencyEnabled,omitempty" xml:"SharedHybridConcurrencyEnabled,omitempty"`
	// The instance status.
	//
	// example:
	//
	// Published
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The instance ID. If UnionSource is set to CCC, this parameter indicates the ID of the Cloud Call Center instance.
	//
	// example:
	//
	// zhyl
	UnionInstanceId *string `json:"UnionInstanceId,omitempty" xml:"UnionInstanceId,omitempty"`
	// The source. Valid values:
	//
	// - CCC: Cloud Call Center.
	//
	// example:
	//
	// CCC
	UnionSource *string `json:"UnionSource,omitempty" xml:"UnionSource,omitempty"`
}

func (s ListInstancesResponseBodyInstances) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesResponseBodyInstances) GoString() string {
	return s.String()
}

func (s *ListInstancesResponseBodyInstances) GetApplicableOperations() []*string {
	return s.ApplicableOperations
}

func (s *ListInstancesResponseBodyInstances) GetConcurrency() *int64 {
	return s.Concurrency
}

func (s *ListInstancesResponseBodyInstances) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListInstancesResponseBodyInstances) GetDescription() *string {
	return s.Description
}

func (s *ListInstancesResponseBodyInstances) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListInstancesResponseBodyInstances) GetMaxAvailableConcurrency() *int64 {
	return s.MaxAvailableConcurrency
}

func (s *ListInstancesResponseBodyInstances) GetModifyTime() *int64 {
	return s.ModifyTime
}

func (s *ListInstancesResponseBodyInstances) GetModifyUserName() *string {
	return s.ModifyUserName
}

func (s *ListInstancesResponseBodyInstances) GetName() *string {
	return s.Name
}

func (s *ListInstancesResponseBodyInstances) GetNluServiceParamsJson() *string {
	return s.NluServiceParamsJson
}

func (s *ListInstancesResponseBodyInstances) GetNumbers() []*string {
	return s.Numbers
}

func (s *ListInstancesResponseBodyInstances) GetSharedConcurrencyEnabled() *bool {
	return s.SharedConcurrencyEnabled
}

func (s *ListInstancesResponseBodyInstances) GetSharedHybridConcurrencyEnabled() *bool {
	return s.SharedHybridConcurrencyEnabled
}

func (s *ListInstancesResponseBodyInstances) GetStatus() *string {
	return s.Status
}

func (s *ListInstancesResponseBodyInstances) GetUnionInstanceId() *string {
	return s.UnionInstanceId
}

func (s *ListInstancesResponseBodyInstances) GetUnionSource() *string {
	return s.UnionSource
}

func (s *ListInstancesResponseBodyInstances) SetApplicableOperations(v []*string) *ListInstancesResponseBodyInstances {
	s.ApplicableOperations = v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetConcurrency(v int64) *ListInstancesResponseBodyInstances {
	s.Concurrency = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetCreateTime(v int64) *ListInstancesResponseBodyInstances {
	s.CreateTime = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetDescription(v string) *ListInstancesResponseBodyInstances {
	s.Description = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetInstanceId(v string) *ListInstancesResponseBodyInstances {
	s.InstanceId = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetMaxAvailableConcurrency(v int64) *ListInstancesResponseBodyInstances {
	s.MaxAvailableConcurrency = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetModifyTime(v int64) *ListInstancesResponseBodyInstances {
	s.ModifyTime = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetModifyUserName(v string) *ListInstancesResponseBodyInstances {
	s.ModifyUserName = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetName(v string) *ListInstancesResponseBodyInstances {
	s.Name = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetNluServiceParamsJson(v string) *ListInstancesResponseBodyInstances {
	s.NluServiceParamsJson = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetNumbers(v []*string) *ListInstancesResponseBodyInstances {
	s.Numbers = v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetSharedConcurrencyEnabled(v bool) *ListInstancesResponseBodyInstances {
	s.SharedConcurrencyEnabled = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetSharedHybridConcurrencyEnabled(v bool) *ListInstancesResponseBodyInstances {
	s.SharedHybridConcurrencyEnabled = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetStatus(v string) *ListInstancesResponseBodyInstances {
	s.Status = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetUnionInstanceId(v string) *ListInstancesResponseBodyInstances {
	s.UnionInstanceId = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) SetUnionSource(v string) *ListInstancesResponseBodyInstances {
	s.UnionSource = &v
	return s
}

func (s *ListInstancesResponseBodyInstances) Validate() error {
	return dara.Validate(s)
}

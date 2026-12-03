// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateComputeQuotaPlanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *UpdateComputeQuotaPlanRequest
	GetName() *string
	SetQuota(v *UpdateComputeQuotaPlanRequestQuota) *UpdateComputeQuotaPlanRequest
	GetQuota() *UpdateComputeQuotaPlanRequestQuota
}

type UpdateComputeQuotaPlanRequest struct {
	// The name of the quota plan.
	//
	// This parameter is required.
	//
	// example:
	//
	// planA
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The quota properties.
	Quota *UpdateComputeQuotaPlanRequestQuota `json:"quota,omitempty" xml:"quota,omitempty" type:"Struct"`
}

func (s UpdateComputeQuotaPlanRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateComputeQuotaPlanRequest) GoString() string {
	return s.String()
}

func (s *UpdateComputeQuotaPlanRequest) GetName() *string {
	return s.Name
}

func (s *UpdateComputeQuotaPlanRequest) GetQuota() *UpdateComputeQuotaPlanRequestQuota {
	return s.Quota
}

func (s *UpdateComputeQuotaPlanRequest) SetName(v string) *UpdateComputeQuotaPlanRequest {
	s.Name = &v
	return s
}

func (s *UpdateComputeQuotaPlanRequest) SetQuota(v *UpdateComputeQuotaPlanRequestQuota) *UpdateComputeQuotaPlanRequest {
	s.Quota = v
	return s
}

func (s *UpdateComputeQuotaPlanRequest) Validate() error {
	if s.Quota != nil {
		if err := s.Quota.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateComputeQuotaPlanRequestQuota struct {
	// The properties of the level-1 quota.
	Parameter *UpdateComputeQuotaPlanRequestQuotaParameter `json:"parameter,omitempty" xml:"parameter,omitempty" type:"Struct"`
	// The list of level-2 quotas.
	SubQuotaInfoList []*UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoList `json:"subQuotaInfoList,omitempty" xml:"subQuotaInfoList,omitempty" type:"Repeated"`
}

func (s UpdateComputeQuotaPlanRequestQuota) String() string {
	return dara.Prettify(s)
}

func (s UpdateComputeQuotaPlanRequestQuota) GoString() string {
	return s.String()
}

func (s *UpdateComputeQuotaPlanRequestQuota) GetParameter() *UpdateComputeQuotaPlanRequestQuotaParameter {
	return s.Parameter
}

func (s *UpdateComputeQuotaPlanRequestQuota) GetSubQuotaInfoList() []*UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoList {
	return s.SubQuotaInfoList
}

func (s *UpdateComputeQuotaPlanRequestQuota) SetParameter(v *UpdateComputeQuotaPlanRequestQuotaParameter) *UpdateComputeQuotaPlanRequestQuota {
	s.Parameter = v
	return s
}

func (s *UpdateComputeQuotaPlanRequestQuota) SetSubQuotaInfoList(v []*UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoList) *UpdateComputeQuotaPlanRequestQuota {
	s.SubQuotaInfoList = v
	return s
}

func (s *UpdateComputeQuotaPlanRequestQuota) Validate() error {
	if s.Parameter != nil {
		if err := s.Parameter.Validate(); err != nil {
			return err
		}
	}
	if s.SubQuotaInfoList != nil {
		for _, item := range s.SubQuotaInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateComputeQuotaPlanRequestQuotaParameter struct {
	// The auto-scaling upper limit for general-purpose CPU computing of the level-1 quota, in CUs. The value must be a non-negative integer and cannot exceed the maxCU of the level-1 quota. A value of 0 indicates that auto-scaling is disabled. If you do not specify this parameter when you call the UpdateComputeQuotaPlan operation, the original value of the plan is retained. The auto-scaling upper limit of a level-2 quota for general-purpose CPU computing cannot exceed this value. If the upper limit is not configured, it is treated as 0 during validation. If you change the level-1 upper limit to 0, you must also explicitly set the upper limit to 0 in the same request for all level-2 quotas for general-purpose CPU computing that originally had a positive upper limit.
	//
	// example:
	//
	// 10
	AutoScaleCPULimit *int64 `json:"autoScaleCPULimit,omitempty" xml:"autoScaleCPULimit,omitempty"`
	// The number of elastic reserved CUs for the level-1 quota.
	//
	// >
	//
	// > - The ElasticReservedCU of the level-1 quota must be a multiple of 50.
	//
	// > - The ElasticReservedCU of the level-1 quota must be greater than or equal to 0.
	//
	// > - The ElasticReservedCU of the level-1 quota must be less than or equal to the MaxCU of the level-1 quota.
	//
	// This parameter is required.
	//
	// example:
	//
	// 50
	ElasticReservedCU *int64 `json:"elasticReservedCU,omitempty" xml:"elasticReservedCU,omitempty"`
}

func (s UpdateComputeQuotaPlanRequestQuotaParameter) String() string {
	return dara.Prettify(s)
}

func (s UpdateComputeQuotaPlanRequestQuotaParameter) GoString() string {
	return s.String()
}

func (s *UpdateComputeQuotaPlanRequestQuotaParameter) GetAutoScaleCPULimit() *int64 {
	return s.AutoScaleCPULimit
}

func (s *UpdateComputeQuotaPlanRequestQuotaParameter) GetElasticReservedCU() *int64 {
	return s.ElasticReservedCU
}

func (s *UpdateComputeQuotaPlanRequestQuotaParameter) SetAutoScaleCPULimit(v int64) *UpdateComputeQuotaPlanRequestQuotaParameter {
	s.AutoScaleCPULimit = &v
	return s
}

func (s *UpdateComputeQuotaPlanRequestQuotaParameter) SetElasticReservedCU(v int64) *UpdateComputeQuotaPlanRequestQuotaParameter {
	s.ElasticReservedCU = &v
	return s
}

func (s *UpdateComputeQuotaPlanRequestQuotaParameter) Validate() error {
	return dara.Validate(s)
}

type UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoList struct {
	// The nickname of the level-2 quota.
	//
	// This parameter is required.
	//
	// example:
	//
	// os_ComputeQuota
	NickName *string `json:"nickName,omitempty" xml:"nickName,omitempty"`
	// The properties of the level-2 quota.
	Parameter *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter `json:"parameter,omitempty" xml:"parameter,omitempty" type:"Struct"`
}

func (s UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoList) String() string {
	return dara.Prettify(s)
}

func (s UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoList) GoString() string {
	return s.String()
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoList) GetNickName() *string {
	return s.NickName
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoList) GetParameter() *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter {
	return s.Parameter
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoList) SetNickName(v string) *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoList {
	s.NickName = &v
	return s
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoList) SetParameter(v *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter) *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoList {
	s.Parameter = v
	return s
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoList) Validate() error {
	if s.Parameter != nil {
		if err := s.Parameter.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter struct {
	// The auto-scaling upper limit for general-purpose CPU computing of the level-2 quota, in CUs. The value must be a non-negative integer and cannot exceed the auto-scaling upper limit of the level-1 quota. A value of 0 indicates that auto-scaling is disabled. If you do not specify this parameter when you call the UpdateComputeQuotaPlan operation, the original value of the plan is retained. If the upper limit is not configured, it is treated as 0 during validation. Therefore, if the level-1 upper limit is 0 or not configured, the upper limit of the level-2 quota for general-purpose CPU computing cannot be a positive number.
	//
	// example:
	//
	// 5
	AutoScaleCPULimit *int64 `json:"autoScaleCPULimit,omitempty" xml:"autoScaleCPULimit,omitempty"`
	// The number of elastic reserved CUs.
	//
	// >
	//
	// > - The ElasticReservedCU of the level-2 quota must be greater than or equal to 0.
	//
	// > - The sum of the ElasticReservedCU of all level-2 quotas must be equal to the ElasticReservedCU of the level-1 quota.
	//
	// This parameter is required.
	//
	// example:
	//
	// 50
	ElasticReservedCU *int64 `json:"elasticReservedCU,omitempty" xml:"elasticReservedCU,omitempty"`
	// The upper limit of reserved CUs.
	//
	// >
	//
	// > - The maxCU of the level-2 quota cannot exceed the maxCU of the level-1 quota.
	//
	// This parameter is required.
	//
	// example:
	//
	// 50
	MaxCU *int64 `json:"maxCU,omitempty" xml:"maxCU,omitempty"`
	// The guaranteed number of reserved CUs.
	//
	// >
	//
	// > - The sum of the minCU of all level-2 quotas must be equal to the minCU of the level-1 quota.
	//
	// > - The minCU of the level-2 quota cannot exceed its own maxCU.
	//
	// This parameter is required.
	//
	// example:
	//
	// 50
	MinCU *int64 `json:"minCU,omitempty" xml:"minCU,omitempty"`
}

func (s UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter) String() string {
	return dara.Prettify(s)
}

func (s UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter) GoString() string {
	return s.String()
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter) GetAutoScaleCPULimit() *int64 {
	return s.AutoScaleCPULimit
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter) GetElasticReservedCU() *int64 {
	return s.ElasticReservedCU
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter) GetMaxCU() *int64 {
	return s.MaxCU
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter) GetMinCU() *int64 {
	return s.MinCU
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter) SetAutoScaleCPULimit(v int64) *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter {
	s.AutoScaleCPULimit = &v
	return s
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter) SetElasticReservedCU(v int64) *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter {
	s.ElasticReservedCU = &v
	return s
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter) SetMaxCU(v int64) *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter {
	s.MaxCU = &v
	return s
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter) SetMinCU(v int64) *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter {
	s.MinCU = &v
	return s
}

func (s *UpdateComputeQuotaPlanRequestQuotaSubQuotaInfoListParameter) Validate() error {
	return dara.Validate(s)
}

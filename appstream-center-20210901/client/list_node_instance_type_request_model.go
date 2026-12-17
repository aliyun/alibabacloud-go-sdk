// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNodeInstanceTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizRegionId(v string) *ListNodeInstanceTypeRequest
	GetBizRegionId() *string
	SetBizType(v int32) *ListNodeInstanceTypeRequest
	GetBizType() *int32
	SetChargeType(v string) *ListNodeInstanceTypeRequest
	GetChargeType() *string
	SetCpu(v float32) *ListNodeInstanceTypeRequest
	GetCpu() *float32
	SetGpu(v float32) *ListNodeInstanceTypeRequest
	GetGpu() *float32
	SetGpuMemory(v int32) *ListNodeInstanceTypeRequest
	GetGpuMemory() *int32
	SetGpuSpec(v string) *ListNodeInstanceTypeRequest
	GetGpuSpec() *string
	SetInstanceTypeForModify(v string) *ListNodeInstanceTypeRequest
	GetInstanceTypeForModify() *string
	SetLanguage(v string) *ListNodeInstanceTypeRequest
	GetLanguage() *string
	SetMemory(v int32) *ListNodeInstanceTypeRequest
	GetMemory() *int32
	SetModelId(v string) *ListNodeInstanceTypeRequest
	GetModelId() *string
	SetNodeInstanceType(v string) *ListNodeInstanceTypeRequest
	GetNodeInstanceType() *string
	SetNodeInstanceTypeFamily(v string) *ListNodeInstanceTypeRequest
	GetNodeInstanceTypeFamily() *string
	SetOrderBy(v string) *ListNodeInstanceTypeRequest
	GetOrderBy() *string
	SetOrderType(v string) *ListNodeInstanceTypeRequest
	GetOrderType() *string
	SetOsType(v string) *ListNodeInstanceTypeRequest
	GetOsType() *string
	SetPageNumber(v int32) *ListNodeInstanceTypeRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListNodeInstanceTypeRequest
	GetPageSize() *int32
	SetProductType(v string) *ListNodeInstanceTypeRequest
	GetProductType() *string
	SetSortType(v string) *ListNodeInstanceTypeRequest
	GetSortType() *string
}

type ListNodeInstanceTypeRequest struct {
	// The region ID of the resource. For more information about supported regions, see [Limits](https://help.aliyun.com/document_detail/426036.html).
	//
	// example:
	//
	// cn-hangzhou
	BizRegionId *string `json:"BizRegionId,omitempty" xml:"BizRegionId,omitempty"`
	// This parameter is associated only when ProductType is set to WuyingModelServer and ModelId is specified. Default value: 1.
	//
	// example:
	//
	// 1
	BizType *int32 `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The billing method. When pay-as-you-go purchases are disabled for WUYING Model Server, purchase queries are filtered by PrePaid by default. If you specify PostPaid, an empty list is returned.
	//
	// example:
	//
	// PostPaid
	ChargeType *string `json:"ChargeType,omitempty" xml:"ChargeType,omitempty"`
	// The number of CPU cores.
	//
	// example:
	//
	// 2
	Cpu *float32 `json:"Cpu,omitempty" xml:"Cpu,omitempty"`
	// The number of GPUs.
	//
	// example:
	//
	// 1
	Gpu *float32 `json:"Gpu,omitempty" xml:"Gpu,omitempty"`
	// The GPU memory size. This value is applicable to GPU-accelerated cloud computers. Unit: MB.
	//
	// example:
	//
	// 2048
	GpuMemory *int32 `json:"GpuMemory,omitempty" xml:"GpuMemory,omitempty"`
	// The GPU model for exact match. This parameter takes effect only when you configure WUYING Model Server by model.
	//
	// example:
	//
	// RTX 5880
	GpuSpec *string `json:"GpuSpec,omitempty" xml:"GpuSpec,omitempty"`
	// The current specification of the instance to be modified.
	//
	// example:
	//
	// eds.proworkstation_flagship_elite_ne.32c64g.48g1x
	InstanceTypeForModify *string `json:"InstanceTypeForModify,omitempty" xml:"InstanceTypeForModify,omitempty"`
	// The language type.
	//
	// example:
	//
	// zh-CN
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The memory size. Unit: MB.
	//
	// example:
	//
	// 10240
	Memory *int32 `json:"Memory,omitempty" xml:"Memory,omitempty"`
	// The model ID. Specify this parameter when you configure WUYING Model Server by model.
	//
	// example:
	//
	// demo-model
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The resource specification type to query. If you do not specify this parameter, all specification types are returned.
	//
	// example:
	//
	// appstreaming.vgpu.4c8g.2g
	NodeInstanceType *string `json:"NodeInstanceType,omitempty" xml:"NodeInstanceType,omitempty"`
	// The instance family.
	//
	// example:
	//
	// appstreaming.vgpu
	NodeInstanceTypeFamily *string `json:"NodeInstanceTypeFamily,omitempty" xml:"NodeInstanceTypeFamily,omitempty"`
	// CPU/Memory
	//
	// example:
	//
	// CPU
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The modification type.
	//
	// example:
	//
	// UPGRADE
	OrderType *string `json:"OrderType,omitempty" xml:"OrderType,omitempty"`
	// The supported operating system type.
	//
	// example:
	//
	// Windows
	OsType *string `json:"OsType,omitempty" xml:"OsType,omitempty"`
	// The page number of the returned results.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Valid values: 1 to 100.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The product type.
	//
	// This parameter is required.
	//
	// example:
	//
	// CloudApp
	ProductType *string `json:"ProductType,omitempty" xml:"ProductType,omitempty"`
	// DESC/ASC
	//
	// example:
	//
	// ASC
	SortType *string `json:"SortType,omitempty" xml:"SortType,omitempty"`
}

func (s ListNodeInstanceTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s ListNodeInstanceTypeRequest) GoString() string {
	return s.String()
}

func (s *ListNodeInstanceTypeRequest) GetBizRegionId() *string {
	return s.BizRegionId
}

func (s *ListNodeInstanceTypeRequest) GetBizType() *int32 {
	return s.BizType
}

func (s *ListNodeInstanceTypeRequest) GetChargeType() *string {
	return s.ChargeType
}

func (s *ListNodeInstanceTypeRequest) GetCpu() *float32 {
	return s.Cpu
}

func (s *ListNodeInstanceTypeRequest) GetGpu() *float32 {
	return s.Gpu
}

func (s *ListNodeInstanceTypeRequest) GetGpuMemory() *int32 {
	return s.GpuMemory
}

func (s *ListNodeInstanceTypeRequest) GetGpuSpec() *string {
	return s.GpuSpec
}

func (s *ListNodeInstanceTypeRequest) GetInstanceTypeForModify() *string {
	return s.InstanceTypeForModify
}

func (s *ListNodeInstanceTypeRequest) GetLanguage() *string {
	return s.Language
}

func (s *ListNodeInstanceTypeRequest) GetMemory() *int32 {
	return s.Memory
}

func (s *ListNodeInstanceTypeRequest) GetModelId() *string {
	return s.ModelId
}

func (s *ListNodeInstanceTypeRequest) GetNodeInstanceType() *string {
	return s.NodeInstanceType
}

func (s *ListNodeInstanceTypeRequest) GetNodeInstanceTypeFamily() *string {
	return s.NodeInstanceTypeFamily
}

func (s *ListNodeInstanceTypeRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListNodeInstanceTypeRequest) GetOrderType() *string {
	return s.OrderType
}

func (s *ListNodeInstanceTypeRequest) GetOsType() *string {
	return s.OsType
}

func (s *ListNodeInstanceTypeRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListNodeInstanceTypeRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListNodeInstanceTypeRequest) GetProductType() *string {
	return s.ProductType
}

func (s *ListNodeInstanceTypeRequest) GetSortType() *string {
	return s.SortType
}

func (s *ListNodeInstanceTypeRequest) SetBizRegionId(v string) *ListNodeInstanceTypeRequest {
	s.BizRegionId = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetBizType(v int32) *ListNodeInstanceTypeRequest {
	s.BizType = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetChargeType(v string) *ListNodeInstanceTypeRequest {
	s.ChargeType = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetCpu(v float32) *ListNodeInstanceTypeRequest {
	s.Cpu = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetGpu(v float32) *ListNodeInstanceTypeRequest {
	s.Gpu = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetGpuMemory(v int32) *ListNodeInstanceTypeRequest {
	s.GpuMemory = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetGpuSpec(v string) *ListNodeInstanceTypeRequest {
	s.GpuSpec = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetInstanceTypeForModify(v string) *ListNodeInstanceTypeRequest {
	s.InstanceTypeForModify = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetLanguage(v string) *ListNodeInstanceTypeRequest {
	s.Language = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetMemory(v int32) *ListNodeInstanceTypeRequest {
	s.Memory = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetModelId(v string) *ListNodeInstanceTypeRequest {
	s.ModelId = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetNodeInstanceType(v string) *ListNodeInstanceTypeRequest {
	s.NodeInstanceType = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetNodeInstanceTypeFamily(v string) *ListNodeInstanceTypeRequest {
	s.NodeInstanceTypeFamily = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetOrderBy(v string) *ListNodeInstanceTypeRequest {
	s.OrderBy = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetOrderType(v string) *ListNodeInstanceTypeRequest {
	s.OrderType = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetOsType(v string) *ListNodeInstanceTypeRequest {
	s.OsType = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetPageNumber(v int32) *ListNodeInstanceTypeRequest {
	s.PageNumber = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetPageSize(v int32) *ListNodeInstanceTypeRequest {
	s.PageSize = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetProductType(v string) *ListNodeInstanceTypeRequest {
	s.ProductType = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) SetSortType(v string) *ListNodeInstanceTypeRequest {
	s.SortType = &v
	return s
}

func (s *ListNodeInstanceTypeRequest) Validate() error {
	return dara.Validate(s)
}

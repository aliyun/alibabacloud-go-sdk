// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWuyingServerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DescribeWuyingServerResponseBodyData) *DescribeWuyingServerResponseBody
	GetData() *DescribeWuyingServerResponseBodyData
	SetRequestId(v string) *DescribeWuyingServerResponseBody
	GetRequestId() *string
}

type DescribeWuyingServerResponseBody struct {
	// The development host details.
	Data *DescribeWuyingServerResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeWuyingServerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeWuyingServerResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeWuyingServerResponseBody) GetData() *DescribeWuyingServerResponseBodyData {
	return s.Data
}

func (s *DescribeWuyingServerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeWuyingServerResponseBody) SetData(v *DescribeWuyingServerResponseBodyData) *DescribeWuyingServerResponseBody {
	s.Data = v
	return s
}

func (s *DescribeWuyingServerResponseBody) SetRequestId(v string) *DescribeWuyingServerResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeWuyingServerResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeWuyingServerResponseBodyData struct {
	// The bandwidth. Unit: Mbit/s.
	//
	// example:
	//
	// 10
	Bandwidth *int32 `json:"Bandwidth,omitempty" xml:"Bandwidth,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	BizRegionId *string `json:"BizRegionId,omitempty" xml:"BizRegionId,omitempty"`
	// The billing method.
	//
	// example:
	//
	// PrePaid
	ChargeType *string `json:"ChargeType,omitempty" xml:"ChargeType,omitempty"`
	// The creation time, in the 12-hour US English date and time format.
	//
	// example:
	//
	// Sep 2, 2026 1:46:41 PM
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The maximum number of private IP addresses per elastic network interface (ENI), including the primary IP address.
	//
	// example:
	//
	// 10
	EniPrivateIpAddressQuantity *int32 `json:"EniPrivateIpAddressQuantity,omitempty" xml:"EniPrivateIpAddressQuantity,omitempty"`
	// The expiration time, in the 12-hour US English date and time format.
	//
	// example:
	//
	// Oct 3, 2026 12:00:00 AM
	ExpiredTime *string `json:"ExpiredTime,omitempty" xml:"ExpiredTime,omitempty"`
	// The image ID.
	//
	// example:
	//
	// img-bp1234567890abcde
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The image name.
	//
	// example:
	//
	// Ubuntu 22.04
	ImageName *string `json:"ImageName,omitempty" xml:"ImageName,omitempty"`
	// The internal IP address.
	//
	// example:
	//
	// 10.0.0.1
	NetworkInterfaceIp *string `json:"NetworkInterfaceIp,omitempty" xml:"NetworkInterfaceIp,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// cn-hangzhou+dir-abc123
	OfficeSiteId *string `json:"OfficeSiteId,omitempty" xml:"OfficeSiteId,omitempty"`
	// The workspace name.
	//
	// example:
	//
	// Default workspace
	OfficeSiteName *string `json:"OfficeSiteName,omitempty" xml:"OfficeSiteName,omitempty"`
	// The workspace type.
	//
	// example:
	//
	// Simple
	OfficeSiteType *string `json:"OfficeSiteType,omitempty" xml:"OfficeSiteType,omitempty"`
	// The operating system type.
	//
	// example:
	//
	// Linux
	OsType *string `json:"OsType,omitempty" xml:"OsType,omitempty"`
	// The set of private IP addresses, including the primary and secondary IP addresses.
	PrivateIpSets []*DescribeWuyingServerResponseBodyDataPrivateIpSets `json:"PrivateIpSets,omitempty" xml:"PrivateIpSets,omitempty" type:"Repeated"`
	// The instance type information.
	ServerInstanceTypeInfo *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo `json:"ServerInstanceTypeInfo,omitempty" xml:"ServerInstanceTypeInfo,omitempty" type:"Struct"`
	// The model workstation information. This parameter is returned when a real model ID is configured for the delivery group.
	ServerModelInfo *DescribeWuyingServerResponseBodyDataServerModelInfo `json:"ServerModelInfo,omitempty" xml:"ServerModelInfo,omitempty" type:"Struct"`
	// The status of the development host.
	//
	// example:
	//
	// Running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Whether ASP streaming connection is supported.
	//
	// example:
	//
	// true
	SupportASP *bool `json:"SupportASP,omitempty" xml:"SupportASP,omitempty"`
	// The type of the system cloud disk.
	//
	// example:
	//
	// cloud_essd
	SystemDiskCategory *string `json:"SystemDiskCategory,omitempty" xml:"SystemDiskCategory,omitempty"`
	// The size of the system cloud disk. Unit: GB.
	//
	// example:
	//
	// 80
	SystemDiskSize *int32 `json:"SystemDiskSize,omitempty" xml:"SystemDiskSize,omitempty"`
	// The ID of the development host.
	//
	// example:
	//
	// aig-bp1234567890abcde
	WuyingServerId *string `json:"WuyingServerId,omitempty" xml:"WuyingServerId,omitempty"`
	// The name of the development host.
	//
	// example:
	//
	// my-dev-server
	WuyingServerName *string `json:"WuyingServerName,omitempty" xml:"WuyingServerName,omitempty"`
}

func (s DescribeWuyingServerResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeWuyingServerResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeWuyingServerResponseBodyData) GetBandwidth() *int32 {
	return s.Bandwidth
}

func (s *DescribeWuyingServerResponseBodyData) GetBizRegionId() *string {
	return s.BizRegionId
}

func (s *DescribeWuyingServerResponseBodyData) GetChargeType() *string {
	return s.ChargeType
}

func (s *DescribeWuyingServerResponseBodyData) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeWuyingServerResponseBodyData) GetEniPrivateIpAddressQuantity() *int32 {
	return s.EniPrivateIpAddressQuantity
}

func (s *DescribeWuyingServerResponseBodyData) GetExpiredTime() *string {
	return s.ExpiredTime
}

func (s *DescribeWuyingServerResponseBodyData) GetImageId() *string {
	return s.ImageId
}

func (s *DescribeWuyingServerResponseBodyData) GetImageName() *string {
	return s.ImageName
}

func (s *DescribeWuyingServerResponseBodyData) GetNetworkInterfaceIp() *string {
	return s.NetworkInterfaceIp
}

func (s *DescribeWuyingServerResponseBodyData) GetOfficeSiteId() *string {
	return s.OfficeSiteId
}

func (s *DescribeWuyingServerResponseBodyData) GetOfficeSiteName() *string {
	return s.OfficeSiteName
}

func (s *DescribeWuyingServerResponseBodyData) GetOfficeSiteType() *string {
	return s.OfficeSiteType
}

func (s *DescribeWuyingServerResponseBodyData) GetOsType() *string {
	return s.OsType
}

func (s *DescribeWuyingServerResponseBodyData) GetPrivateIpSets() []*DescribeWuyingServerResponseBodyDataPrivateIpSets {
	return s.PrivateIpSets
}

func (s *DescribeWuyingServerResponseBodyData) GetServerInstanceTypeInfo() *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo {
	return s.ServerInstanceTypeInfo
}

func (s *DescribeWuyingServerResponseBodyData) GetServerModelInfo() *DescribeWuyingServerResponseBodyDataServerModelInfo {
	return s.ServerModelInfo
}

func (s *DescribeWuyingServerResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *DescribeWuyingServerResponseBodyData) GetSupportASP() *bool {
	return s.SupportASP
}

func (s *DescribeWuyingServerResponseBodyData) GetSystemDiskCategory() *string {
	return s.SystemDiskCategory
}

func (s *DescribeWuyingServerResponseBodyData) GetSystemDiskSize() *int32 {
	return s.SystemDiskSize
}

func (s *DescribeWuyingServerResponseBodyData) GetWuyingServerId() *string {
	return s.WuyingServerId
}

func (s *DescribeWuyingServerResponseBodyData) GetWuyingServerName() *string {
	return s.WuyingServerName
}

func (s *DescribeWuyingServerResponseBodyData) SetBandwidth(v int32) *DescribeWuyingServerResponseBodyData {
	s.Bandwidth = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetBizRegionId(v string) *DescribeWuyingServerResponseBodyData {
	s.BizRegionId = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetChargeType(v string) *DescribeWuyingServerResponseBodyData {
	s.ChargeType = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetCreateTime(v string) *DescribeWuyingServerResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetEniPrivateIpAddressQuantity(v int32) *DescribeWuyingServerResponseBodyData {
	s.EniPrivateIpAddressQuantity = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetExpiredTime(v string) *DescribeWuyingServerResponseBodyData {
	s.ExpiredTime = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetImageId(v string) *DescribeWuyingServerResponseBodyData {
	s.ImageId = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetImageName(v string) *DescribeWuyingServerResponseBodyData {
	s.ImageName = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetNetworkInterfaceIp(v string) *DescribeWuyingServerResponseBodyData {
	s.NetworkInterfaceIp = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetOfficeSiteId(v string) *DescribeWuyingServerResponseBodyData {
	s.OfficeSiteId = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetOfficeSiteName(v string) *DescribeWuyingServerResponseBodyData {
	s.OfficeSiteName = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetOfficeSiteType(v string) *DescribeWuyingServerResponseBodyData {
	s.OfficeSiteType = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetOsType(v string) *DescribeWuyingServerResponseBodyData {
	s.OsType = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetPrivateIpSets(v []*DescribeWuyingServerResponseBodyDataPrivateIpSets) *DescribeWuyingServerResponseBodyData {
	s.PrivateIpSets = v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetServerInstanceTypeInfo(v *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) *DescribeWuyingServerResponseBodyData {
	s.ServerInstanceTypeInfo = v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetServerModelInfo(v *DescribeWuyingServerResponseBodyDataServerModelInfo) *DescribeWuyingServerResponseBodyData {
	s.ServerModelInfo = v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetStatus(v string) *DescribeWuyingServerResponseBodyData {
	s.Status = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetSupportASP(v bool) *DescribeWuyingServerResponseBodyData {
	s.SupportASP = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetSystemDiskCategory(v string) *DescribeWuyingServerResponseBodyData {
	s.SystemDiskCategory = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetSystemDiskSize(v int32) *DescribeWuyingServerResponseBodyData {
	s.SystemDiskSize = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetWuyingServerId(v string) *DescribeWuyingServerResponseBodyData {
	s.WuyingServerId = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) SetWuyingServerName(v string) *DescribeWuyingServerResponseBodyData {
	s.WuyingServerName = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyData) Validate() error {
	if s.PrivateIpSets != nil {
		for _, item := range s.PrivateIpSets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ServerInstanceTypeInfo != nil {
		if err := s.ServerInstanceTypeInfo.Validate(); err != nil {
			return err
		}
	}
	if s.ServerModelInfo != nil {
		if err := s.ServerModelInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeWuyingServerResponseBodyDataPrivateIpSets struct {
	// Indicates whether the IP address is the primary private IP address. Valid values:
	//
	// - true: The IP address is the primary private IP address.
	//
	// - false: The IP address is a secondary private IP address.
	//
	// example:
	//
	// true
	Primary *bool `json:"Primary,omitempty" xml:"Primary,omitempty"`
	// The private IP address.
	//
	// example:
	//
	// 10.0.0.1
	PrivateIpAddress *string `json:"PrivateIpAddress,omitempty" xml:"PrivateIpAddress,omitempty"`
}

func (s DescribeWuyingServerResponseBodyDataPrivateIpSets) String() string {
	return dara.Prettify(s)
}

func (s DescribeWuyingServerResponseBodyDataPrivateIpSets) GoString() string {
	return s.String()
}

func (s *DescribeWuyingServerResponseBodyDataPrivateIpSets) GetPrimary() *bool {
	return s.Primary
}

func (s *DescribeWuyingServerResponseBodyDataPrivateIpSets) GetPrivateIpAddress() *string {
	return s.PrivateIpAddress
}

func (s *DescribeWuyingServerResponseBodyDataPrivateIpSets) SetPrimary(v bool) *DescribeWuyingServerResponseBodyDataPrivateIpSets {
	s.Primary = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataPrivateIpSets) SetPrivateIpAddress(v string) *DescribeWuyingServerResponseBodyDataPrivateIpSets {
	s.PrivateIpAddress = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataPrivateIpSets) Validate() error {
	return dara.Validate(s)
}

type DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo struct {
	// The number of CPU cores.
	//
	// example:
	//
	// 4
	Cpu *string `json:"Cpu,omitempty" xml:"Cpu,omitempty"`
	// The number of GPUs, represented as a string.
	//
	// example:
	//
	// 1.00
	Gpu *string `json:"Gpu,omitempty" xml:"Gpu,omitempty"`
	// The GPU memory size in MB.
	//
	// example:
	//
	// 16384
	GpuMemory *int32 `json:"GpuMemory,omitempty" xml:"GpuMemory,omitempty"`
	// The description of the GPU specifications.
	//
	// example:
	//
	// NVIDIA T4
	GpuSpec *string `json:"GpuSpec,omitempty" xml:"GpuSpec,omitempty"`
	// The memory size in MB.
	//
	// example:
	//
	// 8192
	Memory *int32 `json:"Memory,omitempty" xml:"Memory,omitempty"`
	// The instance type.
	//
	// example:
	//
	// appstreaming.general.4c8g
	ServerInstanceType *string `json:"ServerInstanceType,omitempty" xml:"ServerInstanceType,omitempty"`
}

func (s DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) GoString() string {
	return s.String()
}

func (s *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) GetCpu() *string {
	return s.Cpu
}

func (s *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) GetGpu() *string {
	return s.Gpu
}

func (s *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) GetGpuMemory() *int32 {
	return s.GpuMemory
}

func (s *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) GetGpuSpec() *string {
	return s.GpuSpec
}

func (s *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) GetMemory() *int32 {
	return s.Memory
}

func (s *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) GetServerInstanceType() *string {
	return s.ServerInstanceType
}

func (s *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) SetCpu(v string) *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo {
	s.Cpu = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) SetGpu(v string) *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo {
	s.Gpu = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) SetGpuMemory(v int32) *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo {
	s.GpuMemory = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) SetGpuSpec(v string) *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo {
	s.GpuSpec = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) SetMemory(v int32) *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo {
	s.Memory = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) SetServerInstanceType(v string) *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo {
	s.ServerInstanceType = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerInstanceTypeInfo) Validate() error {
	return dara.Validate(s)
}

type DescribeWuyingServerResponseBodyDataServerModelInfo struct {
	// The default inference engine in the deployment configuration.
	//
	// example:
	//
	// vLLM
	InferenceEngine *string `json:"InferenceEngine,omitempty" xml:"InferenceEngine,omitempty"`
	// The list of input modalities for the model.
	//
	// example:
	//
	// ["text"]
	InputModalities []*string `json:"InputModalities,omitempty" xml:"InputModalities,omitempty" type:"Repeated"`
	// The maximum context length in the runtime configuration. Unit: tokens.
	//
	// example:
	//
	// 16384
	MaxModelLen *int64 `json:"MaxModelLen,omitempty" xml:"MaxModelLen,omitempty"`
	// The maximum concurrency in the runtime configuration.
	//
	// example:
	//
	// 4
	MaxNumSeqs *int32 `json:"MaxNumSeqs,omitempty" xml:"MaxNumSeqs,omitempty"`
	// The model access method. Valid values:
	//
	// - Normal: Standard access.
	//
	// - Lan: Local area network (LAN) access.
	//
	// example:
	//
	// Lan
	ModelAccessMethod *string `json:"ModelAccessMethod,omitempty" xml:"ModelAccessMethod,omitempty"`
	// The real model ID associated with the workstation.
	//
	// example:
	//
	// demo-model
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The display name of the model.
	//
	// example:
	//
	// Sample model
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The model service inference status reported by the unique persistent session of the workstation. This parameter is omitted when no status is available.
	//
	// example:
	//
	// Running
	ModelServiceInferenceStatus *string `json:"ModelServiceInferenceStatus,omitempty" xml:"ModelServiceInferenceStatus,omitempty"`
	// The list of output modalities for the model.
	//
	// example:
	//
	// ["text"]
	OutputModalities []*string `json:"OutputModalities,omitempty" xml:"OutputModalities,omitempty" type:"Repeated"`
	// The model runtime parameters saved when the workstation is created. The key names and JSON value types are returned based on the purchased specifications.
	//
	// example:
	//
	// {"serviceType":"ref2va","steps":20}
	RunConfig map[string]interface{} `json:"RunConfig,omitempty" xml:"RunConfig,omitempty"`
	// The custom model ID used when connecting to the model service.
	//
	// example:
	//
	// demo-model
	ServedModelName *string `json:"ServedModelName,omitempty" xml:"ServedModelName,omitempty"`
}

func (s DescribeWuyingServerResponseBodyDataServerModelInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeWuyingServerResponseBodyDataServerModelInfo) GoString() string {
	return s.String()
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) GetInferenceEngine() *string {
	return s.InferenceEngine
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) GetInputModalities() []*string {
	return s.InputModalities
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) GetMaxModelLen() *int64 {
	return s.MaxModelLen
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) GetMaxNumSeqs() *int32 {
	return s.MaxNumSeqs
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) GetModelAccessMethod() *string {
	return s.ModelAccessMethod
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) GetModelId() *string {
	return s.ModelId
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) GetModelName() *string {
	return s.ModelName
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) GetModelServiceInferenceStatus() *string {
	return s.ModelServiceInferenceStatus
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) GetOutputModalities() []*string {
	return s.OutputModalities
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) GetRunConfig() map[string]interface{} {
	return s.RunConfig
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) GetServedModelName() *string {
	return s.ServedModelName
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) SetInferenceEngine(v string) *DescribeWuyingServerResponseBodyDataServerModelInfo {
	s.InferenceEngine = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) SetInputModalities(v []*string) *DescribeWuyingServerResponseBodyDataServerModelInfo {
	s.InputModalities = v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) SetMaxModelLen(v int64) *DescribeWuyingServerResponseBodyDataServerModelInfo {
	s.MaxModelLen = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) SetMaxNumSeqs(v int32) *DescribeWuyingServerResponseBodyDataServerModelInfo {
	s.MaxNumSeqs = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) SetModelAccessMethod(v string) *DescribeWuyingServerResponseBodyDataServerModelInfo {
	s.ModelAccessMethod = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) SetModelId(v string) *DescribeWuyingServerResponseBodyDataServerModelInfo {
	s.ModelId = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) SetModelName(v string) *DescribeWuyingServerResponseBodyDataServerModelInfo {
	s.ModelName = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) SetModelServiceInferenceStatus(v string) *DescribeWuyingServerResponseBodyDataServerModelInfo {
	s.ModelServiceInferenceStatus = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) SetOutputModalities(v []*string) *DescribeWuyingServerResponseBodyDataServerModelInfo {
	s.OutputModalities = v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) SetRunConfig(v map[string]interface{}) *DescribeWuyingServerResponseBodyDataServerModelInfo {
	s.RunConfig = v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) SetServedModelName(v string) *DescribeWuyingServerResponseBodyDataServerModelInfo {
	s.ServedModelName = &v
	return s
}

func (s *DescribeWuyingServerResponseBodyDataServerModelInfo) Validate() error {
	return dara.Validate(s)
}

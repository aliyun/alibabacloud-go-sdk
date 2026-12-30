// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNodeInstanceTypeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetNodeInstanceTypeModels(v []*ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) *ListNodeInstanceTypeResponseBody
	GetNodeInstanceTypeModels() []*ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels
	SetPageNumber(v int32) *ListNodeInstanceTypeResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListNodeInstanceTypeResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListNodeInstanceTypeResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListNodeInstanceTypeResponseBody
	GetTotalCount() *int32
}

type ListNodeInstanceTypeResponseBody struct {
	// The list of resource specifications.
	NodeInstanceTypeModels []*ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels `json:"NodeInstanceTypeModels,omitempty" xml:"NodeInstanceTypeModels,omitempty" type:"Repeated"`
	// The page number of the current query results.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of query results per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of query results.
	//
	// example:
	//
	// 6
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListNodeInstanceTypeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListNodeInstanceTypeResponseBody) GoString() string {
	return s.String()
}

func (s *ListNodeInstanceTypeResponseBody) GetNodeInstanceTypeModels() []*ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	return s.NodeInstanceTypeModels
}

func (s *ListNodeInstanceTypeResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListNodeInstanceTypeResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListNodeInstanceTypeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListNodeInstanceTypeResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListNodeInstanceTypeResponseBody) SetNodeInstanceTypeModels(v []*ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) *ListNodeInstanceTypeResponseBody {
	s.NodeInstanceTypeModels = v
	return s
}

func (s *ListNodeInstanceTypeResponseBody) SetPageNumber(v int32) *ListNodeInstanceTypeResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBody) SetPageSize(v int32) *ListNodeInstanceTypeResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBody) SetRequestId(v string) *ListNodeInstanceTypeResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBody) SetTotalCount(v int32) *ListNodeInstanceTypeResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBody) Validate() error {
	if s.NodeInstanceTypeModels != nil {
		for _, item := range s.NodeInstanceTypeModels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels struct {
	// The number of vCPUs.
	//
	// example:
	//
	// 4
	Cpu *string `json:"Cpu,omitempty" xml:"Cpu,omitempty"`
	// The GPU memory capacity of a single full card, in MB. This parameter is empty when not configured.
	//
	// example:
	//
	// 49152
	EcsGpuMemory *int32 `json:"EcsGpuMemory,omitempty" xml:"EcsGpuMemory,omitempty"`
	// The fixed system cloud disk size of the instance type, in GiB. This parameter is not returned if the size is not limited.
	//
	// example:
	//
	// 200
	FixedSystemDiskSize *int32 `json:"FixedSystemDiskSize,omitempty" xml:"FixedSystemDiskSize,omitempty"`
	// The number of GPUs.
	//
	// example:
	//
	// 2
	Gpu *string `json:"Gpu,omitempty" xml:"Gpu,omitempty"`
	// The size of the GPU memory, in MB.
	//
	// example:
	//
	// 8192
	GpuMemory *int64 `json:"GpuMemory,omitempty" xml:"GpuMemory,omitempty"`
	// The GPU model for the optional model specification.
	//
	// example:
	//
	// RTX 5880
	GpuSpec *string `json:"GpuSpec,omitempty" xml:"GpuSpec,omitempty"`
	// The maximum number of concurrent sessions, which is the number of sessions that can be connected to a single resource at the same time. If too many sessions are connected at the same time, the user experience of the application may degrade. The valid values vary based on the resource specification. The valid values for each resource specification are as follows:
	//
	// - appstreaming.general.2c4g: 1
	//
	// - appstreaming.general.4c8g: 1 to 2
	//
	// - appstreaming.general.8c16g: 1 to 4
	//
	// - appstreaming.vgpu.8c16g.4g: 1 to 4
	//
	// - appstreaming.vgpu.8c31g.16g: 1 to 4
	//
	// - appstreaming.vgpu.14c93g.12g: 1 to 7
	//
	// - appstreaming.vgpu.4c10g.2gt4: 1 to 2
	//
	// - appstreaming.vgpu.4c16g.2ga10: 1 to 2
	//
	// - appstreaming.vgpu.8c16g.4g: 1 to 4
	//
	// - appstreaming.vgpu.8c31g.16g: 1 to 4
	//
	// - appstreaming.vgpu.8c16g.4gt4: 1 to 4
	//
	// - appstreaming.vgpu.8c32g.4ga10: 1 to 4
	//
	// - appstreaming.vgpu.12c46g.11g28: 1 to 6
	//
	// - appstreaming.vgpu.14c93g.12g: 1 to 7
	//
	// - appstreaming.vgpu.16c32g.8g: 1 to 8
	//
	// - appstreaming.vgpu.16c62g.8ga10: 1 to 8
	//
	// example:
	//
	// 4
	MaxCapacity *int32 `json:"MaxCapacity,omitempty" xml:"MaxCapacity,omitempty"`
	// The memory size. Unit: MB.
	//
	// example:
	//
	// 8192
	Memory *int64 `json:"Memory,omitempty" xml:"Memory,omitempty"`
	// The ID of the resource specification type.
	//
	// example:
	//
	// appstreaming.vgpu.4c8g.2g
	NodeInstanceType *string `json:"NodeInstanceType,omitempty" xml:"NodeInstanceType,omitempty"`
	// The resource specification family.
	//
	// example:
	//
	// appstreaming.vgpu
	NodeInstanceTypeFamily *string `json:"NodeInstanceTypeFamily,omitempty" xml:"NodeInstanceTypeFamily,omitempty"`
	// The name of the resource specification.
	//
	// example:
	//
	// Wuying-General-purpose_4vCPU8GB
	NodeTypeName *string `json:"NodeTypeName,omitempty" xml:"NodeTypeName,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The deployment parameters of the selected model under the current specification. This parameter is returned when a model is selected.
	WuyingServerModelMetaInfo *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo `json:"WuyingServerModelMetaInfo,omitempty" xml:"WuyingServerModelMetaInfo,omitempty" type:"Struct"`
}

func (s ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) String() string {
	return dara.Prettify(s)
}

func (s ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GoString() string {
	return s.String()
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GetCpu() *string {
	return s.Cpu
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GetEcsGpuMemory() *int32 {
	return s.EcsGpuMemory
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GetFixedSystemDiskSize() *int32 {
	return s.FixedSystemDiskSize
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GetGpu() *string {
	return s.Gpu
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GetGpuMemory() *int64 {
	return s.GpuMemory
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GetGpuSpec() *string {
	return s.GpuSpec
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GetMaxCapacity() *int32 {
	return s.MaxCapacity
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GetMemory() *int64 {
	return s.Memory
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GetNodeInstanceType() *string {
	return s.NodeInstanceType
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GetNodeInstanceTypeFamily() *string {
	return s.NodeInstanceTypeFamily
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GetNodeTypeName() *string {
	return s.NodeTypeName
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GetRequestId() *string {
	return s.RequestId
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) GetWuyingServerModelMetaInfo() *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	return s.WuyingServerModelMetaInfo
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) SetCpu(v string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	s.Cpu = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) SetEcsGpuMemory(v int32) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	s.EcsGpuMemory = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) SetFixedSystemDiskSize(v int32) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	s.FixedSystemDiskSize = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) SetGpu(v string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	s.Gpu = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) SetGpuMemory(v int64) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	s.GpuMemory = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) SetGpuSpec(v string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	s.GpuSpec = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) SetMaxCapacity(v int32) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	s.MaxCapacity = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) SetMemory(v int64) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	s.Memory = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) SetNodeInstanceType(v string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	s.NodeInstanceType = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) SetNodeInstanceTypeFamily(v string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	s.NodeInstanceTypeFamily = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) SetNodeTypeName(v string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	s.NodeTypeName = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) SetRequestId(v string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	s.RequestId = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) SetWuyingServerModelMetaInfo(v *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels {
	s.WuyingServerModelMetaInfo = v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModels) Validate() error {
	if s.WuyingServerModelMetaInfo != nil {
		if err := s.WuyingServerModelMetaInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo struct {
	// The default inference engine of the model under the current specification. This parameter is empty when not configured.
	//
	// example:
	//
	// vLLM
	DefaultInferenceEngine *string `json:"DefaultInferenceEngine,omitempty" xml:"DefaultInferenceEngine,omitempty"`
	// The model description returned in the requested language. This parameter falls back to zh-CN when the corresponding text is missing.
	//
	// example:
	//
	// Supports text generation
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The model display properties for the current specification, such as the output resolution and the reference duration for video generation.
	//
	// example:
	//
	// {"outputResolution":"768P","evaluationTimes":"65–70"}
	DisplayProperties map[string]interface{} `json:"DisplayProperties,omitempty" xml:"DisplayProperties,omitempty"`
	// The reference first token latency, in seconds. This parameter is empty when not evaluated.
	//
	// example:
	//
	// 0.5
	FirstTokenLatencySeconds *float64 `json:"FirstTokenLatencySeconds,omitempty" xml:"FirstTokenLatencySeconds,omitempty"`
	// The ID of the central image used by the model under the current specification.
	//
	// example:
	//
	// m-example-image
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The list of input modalities.
	//
	// example:
	//
	// ["text"]
	InputModalities []*string `json:"InputModalities,omitempty" xml:"InputModalities,omitempty" type:"Repeated"`
	// The reference input processing speed of the entire machine, in tokens/s. This parameter is empty when not configured.
	//
	// example:
	//
	// 500
	MachineInputTokensPerSecond *int64 `json:"MachineInputTokensPerSecond,omitempty" xml:"MachineInputTokensPerSecond,omitempty"`
	// The reference output processing speed of the entire machine, in tokens/s. This parameter is empty when not configured.
	//
	// example:
	//
	// 70
	MachineOutputTokensPerSecond *int64 `json:"MachineOutputTokensPerSecond,omitempty" xml:"MachineOutputTokensPerSecond,omitempty"`
	// The default maximum context length, in tokens.
	//
	// example:
	//
	// 32768
	MaxModelLen *int64 `json:"MaxModelLen,omitempty" xml:"MaxModelLen,omitempty"`
	// The upper limit of the configurable maximum contextual length, in tokens, including the border.
	//
	// example:
	//
	// 65536
	MaxModelLenMax *int64 `json:"MaxModelLenMax,omitempty" xml:"MaxModelLenMax,omitempty"`
	// The lower limit of the configurable maximum contextual length, in tokens, including the border.
	//
	// example:
	//
	// 1024
	MaxModelLenMin *int64 `json:"MaxModelLenMin,omitempty" xml:"MaxModelLenMin,omitempty"`
	// The upper limit of the configurable maximum concurrency, inclusive.
	//
	// example:
	//
	// 16
	MaxNumSeqsMax *int32 `json:"MaxNumSeqsMax,omitempty" xml:"MaxNumSeqsMax,omitempty"`
	// The lower limit of the configurable maximum concurrency, inclusive.
	//
	// example:
	//
	// 1
	MaxNumSeqsMin *int32 `json:"MaxNumSeqsMin,omitempty" xml:"MaxNumSeqsMin,omitempty"`
	// The model ID.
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
	// The list of output modalities.
	//
	// example:
	//
	// ["text"]
	OutputModalities []*string `json:"OutputModalities,omitempty" xml:"OutputModalities,omitempty" type:"Repeated"`
	// Specifies whether the model is recommended to use the current specification. The default value is false when not configured.
	//
	// example:
	//
	// true
	Recommended *bool `json:"Recommended,omitempty" xml:"Recommended,omitempty"`
	// The recommended maximum concurrency.
	//
	// example:
	//
	// 8
	RecommendedMaxNumSeqs *int32 `json:"RecommendedMaxNumSeqs,omitempty" xml:"RecommendedMaxNumSeqs,omitempty"`
	// The model runtime parameters and their default values for the current specification.
	//
	// example:
	//
	// {"serviceType":"fl2va","steps":4}
	RunConfigDefaults map[string]interface{} `json:"RunConfigDefaults,omitempty" xml:"RunConfigDefaults,omitempty"`
	// The list of available values for each runtime parameter. Only parameters configured with enumerations are returned, and the JSON value types of the options are preserved.
	//
	// example:
	//
	// {"serviceType":["fl2va","ref2va"],"steps":[4,20,50]}
	RunConfigOptions map[string][]interface{} `json:"RunConfigOptions,omitempty" xml:"RunConfigOptions,omitempty"`
}

func (s ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) String() string {
	return dara.Prettify(s)
}

func (s ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GoString() string {
	return s.String()
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetDefaultInferenceEngine() *string {
	return s.DefaultInferenceEngine
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetDescription() *string {
	return s.Description
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetDisplayProperties() map[string]interface{} {
	return s.DisplayProperties
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetFirstTokenLatencySeconds() *float64 {
	return s.FirstTokenLatencySeconds
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetImageId() *string {
	return s.ImageId
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetInputModalities() []*string {
	return s.InputModalities
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetMachineInputTokensPerSecond() *int64 {
	return s.MachineInputTokensPerSecond
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetMachineOutputTokensPerSecond() *int64 {
	return s.MachineOutputTokensPerSecond
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetMaxModelLen() *int64 {
	return s.MaxModelLen
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetMaxModelLenMax() *int64 {
	return s.MaxModelLenMax
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetMaxModelLenMin() *int64 {
	return s.MaxModelLenMin
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetMaxNumSeqsMax() *int32 {
	return s.MaxNumSeqsMax
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetMaxNumSeqsMin() *int32 {
	return s.MaxNumSeqsMin
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetModelId() *string {
	return s.ModelId
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetModelName() *string {
	return s.ModelName
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetOutputModalities() []*string {
	return s.OutputModalities
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetRecommended() *bool {
	return s.Recommended
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetRecommendedMaxNumSeqs() *int32 {
	return s.RecommendedMaxNumSeqs
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetRunConfigDefaults() map[string]interface{} {
	return s.RunConfigDefaults
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) GetRunConfigOptions() map[string][]interface{} {
	return s.RunConfigOptions
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetDefaultInferenceEngine(v string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.DefaultInferenceEngine = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetDescription(v string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.Description = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetDisplayProperties(v map[string]interface{}) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.DisplayProperties = v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetFirstTokenLatencySeconds(v float64) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.FirstTokenLatencySeconds = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetImageId(v string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.ImageId = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetInputModalities(v []*string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.InputModalities = v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetMachineInputTokensPerSecond(v int64) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.MachineInputTokensPerSecond = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetMachineOutputTokensPerSecond(v int64) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.MachineOutputTokensPerSecond = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetMaxModelLen(v int64) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.MaxModelLen = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetMaxModelLenMax(v int64) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.MaxModelLenMax = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetMaxModelLenMin(v int64) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.MaxModelLenMin = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetMaxNumSeqsMax(v int32) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.MaxNumSeqsMax = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetMaxNumSeqsMin(v int32) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.MaxNumSeqsMin = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetModelId(v string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.ModelId = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetModelName(v string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.ModelName = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetOutputModalities(v []*string) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.OutputModalities = v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetRecommended(v bool) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.Recommended = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetRecommendedMaxNumSeqs(v int32) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.RecommendedMaxNumSeqs = &v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetRunConfigDefaults(v map[string]interface{}) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.RunConfigDefaults = v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) SetRunConfigOptions(v map[string][]interface{}) *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo {
	s.RunConfigOptions = v
	return s
}

func (s *ListNodeInstanceTypeResponseBodyNodeInstanceTypeModelsWuyingServerModelMetaInfo) Validate() error {
	return dara.Validate(s)
}

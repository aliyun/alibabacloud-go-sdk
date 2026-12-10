// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAvailableModelsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEngine(v string) *DescribeAvailableModelsResponseBody
	GetEngine() *string
	SetEngineVersion(v string) *DescribeAvailableModelsResponseBody
	GetEngineVersion() *string
	SetItems(v []*DescribeAvailableModelsResponseBodyItems) *DescribeAvailableModelsResponseBody
	GetItems() []*DescribeAvailableModelsResponseBodyItems
	SetModelType(v string) *DescribeAvailableModelsResponseBody
	GetModelType() *string
	SetRequestId(v string) *DescribeAvailableModelsResponseBody
	GetRequestId() *string
	SetTuneArch(v string) *DescribeAvailableModelsResponseBody
	GetTuneArch() *string
}

type DescribeAvailableModelsResponseBody struct {
	// The database engine.
	//
	// example:
	//
	// polardb_ai
	Engine *string `json:"Engine,omitempty" xml:"Engine,omitempty"`
	// The DPI engine version.
	//
	// example:
	//
	// 3.0
	EngineVersion *string `json:"EngineVersion,omitempty" xml:"EngineVersion,omitempty"`
	// The list of models.
	Items []*DescribeAvailableModelsResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The model type corresponding to the request.
	//
	// example:
	//
	// custom
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 3AA69096-757C-4647-B36C-29EBC2******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The model fine-tuning architecture.
	//
	// example:
	//
	// swift
	TuneArch *string `json:"TuneArch,omitempty" xml:"TuneArch,omitempty"`
}

func (s DescribeAvailableModelsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAvailableModelsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAvailableModelsResponseBody) GetEngine() *string {
	return s.Engine
}

func (s *DescribeAvailableModelsResponseBody) GetEngineVersion() *string {
	return s.EngineVersion
}

func (s *DescribeAvailableModelsResponseBody) GetItems() []*DescribeAvailableModelsResponseBodyItems {
	return s.Items
}

func (s *DescribeAvailableModelsResponseBody) GetModelType() *string {
	return s.ModelType
}

func (s *DescribeAvailableModelsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAvailableModelsResponseBody) GetTuneArch() *string {
	return s.TuneArch
}

func (s *DescribeAvailableModelsResponseBody) SetEngine(v string) *DescribeAvailableModelsResponseBody {
	s.Engine = &v
	return s
}

func (s *DescribeAvailableModelsResponseBody) SetEngineVersion(v string) *DescribeAvailableModelsResponseBody {
	s.EngineVersion = &v
	return s
}

func (s *DescribeAvailableModelsResponseBody) SetItems(v []*DescribeAvailableModelsResponseBodyItems) *DescribeAvailableModelsResponseBody {
	s.Items = v
	return s
}

func (s *DescribeAvailableModelsResponseBody) SetModelType(v string) *DescribeAvailableModelsResponseBody {
	s.ModelType = &v
	return s
}

func (s *DescribeAvailableModelsResponseBody) SetRequestId(v string) *DescribeAvailableModelsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAvailableModelsResponseBody) SetTuneArch(v string) *DescribeAvailableModelsResponseBody {
	s.TuneArch = &v
	return s
}

func (s *DescribeAvailableModelsResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAvailableModelsResponseBodyItems struct {
	// The registered foundation model.
	//
	// example:
	//
	// qwen3.6-plus
	BaseModelName *string `json:"BaseModelName,omitempty" xml:"BaseModelName,omitempty"`
	// The preview of the full startup command for the default deployment configuration of the model. After selecting the specification and engine, use the corresponding CommandPreview in DescribeModelClassList.
	//
	// example:
	//
	// vllm serve /model/Qwen3-32B --tensor-parallel-size 4 --port 5000
	CommandPreview *string `json:"CommandPreview,omitempty" xml:"CommandPreview,omitempty"`
	// The container startup environment variables of the custom model registration.
	//
	// example:
	//
	// {"HF_HOME":"/cache/hf"}
	ContainerEnv map[string]*string `json:"ContainerEnv,omitempty" xml:"ContainerEnv,omitempty"`
	// The source image address registered by the customer.
	//
	// example:
	//
	// registry.example.com/customer/model:v1
	CustomImageSource *string `json:"CustomImageSource,omitempty" xml:"CustomImageSource,omitempty"`
	// The registration key of the custom model.
	//
	// example:
	//
	// Qwen3-32B
	CustomModelName *string `json:"CustomModelName,omitempty" xml:"CustomModelName,omitempty"`
	// The name of the source OSS bucket.
	//
	// example:
	//
	// model-bucket
	CustomOssBucketName *string `json:"CustomOssBucketName,omitempty" xml:"CustomOssBucketName,omitempty"`
	// The path in the source OSS bucket.
	//
	// example:
	//
	// /models
	CustomOssBucketPath *string `json:"CustomOssBucketPath,omitempty" xml:"CustomOssBucketPath,omitempty"`
	// The deployment specification of the custom model registration.
	//
	// example:
	//
	// polardb.gpu.gn8is.4xlarge
	DBInstanceClass *string `json:"DBInstanceClass,omitempty" xml:"DBInstanceClass,omitempty"`
	// The default input range code returned by the model catalog. Do not infer this value.
	//
	// example:
	//
	// 32k
	DefaultModelInputRange *string `json:"DefaultModelInputRange,omitempty" xml:"DefaultModelInputRange,omitempty"`
	// The direct startup command of the custom model registration.
	//
	// example:
	//
	// python -m vllm.entrypoints.openai.api_server
	DirectCommand *string `json:"DirectCommand,omitempty" xml:"DirectCommand,omitempty"`
	// The display name of the model.
	//
	// example:
	//
	// My Qwen3 32B
	DisplayModelName *string `json:"DisplayModelName,omitempty" xml:"DisplayModelName,omitempty"`
	// The last modification time of the registration.
	//
	// example:
	//
	// 2026-09-07 20:57:20
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The supported GPU card types.
	GpuRequired []*DescribeAvailableModelsResponseBodyItemsGpuRequired `json:"GpuRequired,omitempty" xml:"GpuRequired,omitempty" type:"Repeated"`
	// The image import status. Valid values: Importing, Available, and Failed.
	//
	// example:
	//
	// Available
	ImageImportStatus *string `json:"ImageImportStatus,omitempty" xml:"ImageImportStatus,omitempty"`
	// The image address of the model service registered by the customer.
	//
	// example:
	//
	// registry.example.com/customer/model:v1
	ImageName *string `json:"ImageName,omitempty" xml:"ImageName,omitempty"`
	// The inference engine of the custom model registration.
	//
	// example:
	//
	// vllm
	InferenceEngine *string `json:"InferenceEngine,omitempty" xml:"InferenceEngine,omitempty"`
	// The minimum CPU.
	//
	// example:
	//
	// 8
	MinimumCpu *int64 `json:"MinimumCpu,omitempty" xml:"MinimumCpu,omitempty"`
	// The minimum memory.
	//
	// example:
	//
	// 16384
	MinimumMemory *int64 `json:"MinimumMemory,omitempty" xml:"MinimumMemory,omitempty"`
	// The registration ID of the custom model.
	//
	// example:
	//
	// 1024
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The full list of input range codes returned by the model catalog.
	//
	// example:
	//
	// ["32k","128k"]
	ModelInputRanges []*string `json:"ModelInputRanges,omitempty" xml:"ModelInputRanges,omitempty" type:"Repeated"`
	// The model name.
	//
	// example:
	//
	// Qwen3-32B-GPTQ-Int4
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The startup parameters of the custom model registration.
	//
	// example:
	//
	// {"--max-model-len":"32768"}
	ModelParams map[string]*string `json:"ModelParams,omitempty" xml:"ModelParams,omitempty"`
	// The model series.
	//
	// example:
	//
	// BERT
	ModelSeries *string `json:"ModelSeries,omitempty" xml:"ModelSeries,omitempty"`
	// The model billing specification, which may differ from the deployed model name.
	//
	// example:
	//
	// qwen3-32b
	ModelSpec *string `json:"ModelSpec,omitempty" xml:"ModelSpec,omitempty"`
	// The model type.
	//
	// example:
	//
	// custom
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// The OSS path of the custom model.
	//
	// example:
	//
	// /my-model-bucket/models
	OssPath *string `json:"OssPath,omitempty" xml:"OssPath,omitempty"`
	// The ID of the AI cache instance for the PFS source.
	//
	// example:
	//
	// pfs-example
	PfsInstanceId *string `json:"PfsInstanceId,omitempty" xml:"PfsInstanceId,omitempty"`
	// The absolute weight directory for the PFS source.
	//
	// example:
	//
	// /weights/my-qwen
	PfsPath *string `json:"PfsPath,omitempty" xml:"PfsPath,omitempty"`
	// The model name in the public weight directory.
	//
	// example:
	//
	// qwen3.6-plus
	PublicWeightId *string `json:"PublicWeightId,omitempty" xml:"PublicWeightId,omitempty"`
	// The registered storage region.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The registration version fingerprint of the model-level configuration. Pass this value as is to ExpectedRegistrationVersion when modifying the model-level configuration.
	//
	// example:
	//
	// dd606c9aabc677d318dcd242e17418bd
	RegistrationVersion *string `json:"RegistrationVersion,omitempty" xml:"RegistrationVersion,omitempty"`
	// The weight source. Valid values: oss, pfs, and public.
	//
	// example:
	//
	// pfs
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The supported GPU models.
	SupportedGpuModels []*string `json:"SupportedGpuModels,omitempty" xml:"SupportedGpuModels,omitempty" type:"Repeated"`
	// The model fine-tuning architecture.
	//
	// example:
	//
	// swift
	TuneArch *string `json:"TuneArch,omitempty" xml:"TuneArch,omitempty"`
}

func (s DescribeAvailableModelsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s DescribeAvailableModelsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *DescribeAvailableModelsResponseBodyItems) GetBaseModelName() *string {
	return s.BaseModelName
}

func (s *DescribeAvailableModelsResponseBodyItems) GetCommandPreview() *string {
	return s.CommandPreview
}

func (s *DescribeAvailableModelsResponseBodyItems) GetContainerEnv() map[string]*string {
	return s.ContainerEnv
}

func (s *DescribeAvailableModelsResponseBodyItems) GetCustomImageSource() *string {
	return s.CustomImageSource
}

func (s *DescribeAvailableModelsResponseBodyItems) GetCustomModelName() *string {
	return s.CustomModelName
}

func (s *DescribeAvailableModelsResponseBodyItems) GetCustomOssBucketName() *string {
	return s.CustomOssBucketName
}

func (s *DescribeAvailableModelsResponseBodyItems) GetCustomOssBucketPath() *string {
	return s.CustomOssBucketPath
}

func (s *DescribeAvailableModelsResponseBodyItems) GetDBInstanceClass() *string {
	return s.DBInstanceClass
}

func (s *DescribeAvailableModelsResponseBodyItems) GetDefaultModelInputRange() *string {
	return s.DefaultModelInputRange
}

func (s *DescribeAvailableModelsResponseBodyItems) GetDirectCommand() *string {
	return s.DirectCommand
}

func (s *DescribeAvailableModelsResponseBodyItems) GetDisplayModelName() *string {
	return s.DisplayModelName
}

func (s *DescribeAvailableModelsResponseBodyItems) GetGmtModified() *string {
	return s.GmtModified
}

func (s *DescribeAvailableModelsResponseBodyItems) GetGpuRequired() []*DescribeAvailableModelsResponseBodyItemsGpuRequired {
	return s.GpuRequired
}

func (s *DescribeAvailableModelsResponseBodyItems) GetImageImportStatus() *string {
	return s.ImageImportStatus
}

func (s *DescribeAvailableModelsResponseBodyItems) GetImageName() *string {
	return s.ImageName
}

func (s *DescribeAvailableModelsResponseBodyItems) GetInferenceEngine() *string {
	return s.InferenceEngine
}

func (s *DescribeAvailableModelsResponseBodyItems) GetMinimumCpu() *int64 {
	return s.MinimumCpu
}

func (s *DescribeAvailableModelsResponseBodyItems) GetMinimumMemory() *int64 {
	return s.MinimumMemory
}

func (s *DescribeAvailableModelsResponseBodyItems) GetModelId() *int64 {
	return s.ModelId
}

func (s *DescribeAvailableModelsResponseBodyItems) GetModelInputRanges() []*string {
	return s.ModelInputRanges
}

func (s *DescribeAvailableModelsResponseBodyItems) GetModelName() *string {
	return s.ModelName
}

func (s *DescribeAvailableModelsResponseBodyItems) GetModelParams() map[string]*string {
	return s.ModelParams
}

func (s *DescribeAvailableModelsResponseBodyItems) GetModelSeries() *string {
	return s.ModelSeries
}

func (s *DescribeAvailableModelsResponseBodyItems) GetModelSpec() *string {
	return s.ModelSpec
}

func (s *DescribeAvailableModelsResponseBodyItems) GetModelType() *string {
	return s.ModelType
}

func (s *DescribeAvailableModelsResponseBodyItems) GetOssPath() *string {
	return s.OssPath
}

func (s *DescribeAvailableModelsResponseBodyItems) GetPfsInstanceId() *string {
	return s.PfsInstanceId
}

func (s *DescribeAvailableModelsResponseBodyItems) GetPfsPath() *string {
	return s.PfsPath
}

func (s *DescribeAvailableModelsResponseBodyItems) GetPublicWeightId() *string {
	return s.PublicWeightId
}

func (s *DescribeAvailableModelsResponseBodyItems) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeAvailableModelsResponseBodyItems) GetRegistrationVersion() *string {
	return s.RegistrationVersion
}

func (s *DescribeAvailableModelsResponseBodyItems) GetSource() *string {
	return s.Source
}

func (s *DescribeAvailableModelsResponseBodyItems) GetSupportedGpuModels() []*string {
	return s.SupportedGpuModels
}

func (s *DescribeAvailableModelsResponseBodyItems) GetTuneArch() *string {
	return s.TuneArch
}

func (s *DescribeAvailableModelsResponseBodyItems) SetBaseModelName(v string) *DescribeAvailableModelsResponseBodyItems {
	s.BaseModelName = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetCommandPreview(v string) *DescribeAvailableModelsResponseBodyItems {
	s.CommandPreview = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetContainerEnv(v map[string]*string) *DescribeAvailableModelsResponseBodyItems {
	s.ContainerEnv = v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetCustomImageSource(v string) *DescribeAvailableModelsResponseBodyItems {
	s.CustomImageSource = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetCustomModelName(v string) *DescribeAvailableModelsResponseBodyItems {
	s.CustomModelName = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetCustomOssBucketName(v string) *DescribeAvailableModelsResponseBodyItems {
	s.CustomOssBucketName = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetCustomOssBucketPath(v string) *DescribeAvailableModelsResponseBodyItems {
	s.CustomOssBucketPath = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetDBInstanceClass(v string) *DescribeAvailableModelsResponseBodyItems {
	s.DBInstanceClass = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetDefaultModelInputRange(v string) *DescribeAvailableModelsResponseBodyItems {
	s.DefaultModelInputRange = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetDirectCommand(v string) *DescribeAvailableModelsResponseBodyItems {
	s.DirectCommand = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetDisplayModelName(v string) *DescribeAvailableModelsResponseBodyItems {
	s.DisplayModelName = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetGmtModified(v string) *DescribeAvailableModelsResponseBodyItems {
	s.GmtModified = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetGpuRequired(v []*DescribeAvailableModelsResponseBodyItemsGpuRequired) *DescribeAvailableModelsResponseBodyItems {
	s.GpuRequired = v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetImageImportStatus(v string) *DescribeAvailableModelsResponseBodyItems {
	s.ImageImportStatus = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetImageName(v string) *DescribeAvailableModelsResponseBodyItems {
	s.ImageName = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetInferenceEngine(v string) *DescribeAvailableModelsResponseBodyItems {
	s.InferenceEngine = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetMinimumCpu(v int64) *DescribeAvailableModelsResponseBodyItems {
	s.MinimumCpu = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetMinimumMemory(v int64) *DescribeAvailableModelsResponseBodyItems {
	s.MinimumMemory = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetModelId(v int64) *DescribeAvailableModelsResponseBodyItems {
	s.ModelId = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetModelInputRanges(v []*string) *DescribeAvailableModelsResponseBodyItems {
	s.ModelInputRanges = v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetModelName(v string) *DescribeAvailableModelsResponseBodyItems {
	s.ModelName = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetModelParams(v map[string]*string) *DescribeAvailableModelsResponseBodyItems {
	s.ModelParams = v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetModelSeries(v string) *DescribeAvailableModelsResponseBodyItems {
	s.ModelSeries = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetModelSpec(v string) *DescribeAvailableModelsResponseBodyItems {
	s.ModelSpec = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetModelType(v string) *DescribeAvailableModelsResponseBodyItems {
	s.ModelType = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetOssPath(v string) *DescribeAvailableModelsResponseBodyItems {
	s.OssPath = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetPfsInstanceId(v string) *DescribeAvailableModelsResponseBodyItems {
	s.PfsInstanceId = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetPfsPath(v string) *DescribeAvailableModelsResponseBodyItems {
	s.PfsPath = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetPublicWeightId(v string) *DescribeAvailableModelsResponseBodyItems {
	s.PublicWeightId = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetRegionId(v string) *DescribeAvailableModelsResponseBodyItems {
	s.RegionId = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetRegistrationVersion(v string) *DescribeAvailableModelsResponseBodyItems {
	s.RegistrationVersion = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetSource(v string) *DescribeAvailableModelsResponseBodyItems {
	s.Source = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetSupportedGpuModels(v []*string) *DescribeAvailableModelsResponseBodyItems {
	s.SupportedGpuModels = v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) SetTuneArch(v string) *DescribeAvailableModelsResponseBodyItems {
	s.TuneArch = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItems) Validate() error {
	if s.GpuRequired != nil {
		for _, item := range s.GpuRequired {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAvailableModelsResponseBodyItemsGpuRequired struct {
	// The minimum number of GPU cards.
	//
	// example:
	//
	// 1
	GpuMinCount *string `json:"GpuMinCount,omitempty" xml:"GpuMinCount,omitempty"`
	// The GPU card type.
	//
	// example:
	//
	// NVIDIA A10
	GpuModel *string `json:"GpuModel,omitempty" xml:"GpuModel,omitempty"`
}

func (s DescribeAvailableModelsResponseBodyItemsGpuRequired) String() string {
	return dara.Prettify(s)
}

func (s DescribeAvailableModelsResponseBodyItemsGpuRequired) GoString() string {
	return s.String()
}

func (s *DescribeAvailableModelsResponseBodyItemsGpuRequired) GetGpuMinCount() *string {
	return s.GpuMinCount
}

func (s *DescribeAvailableModelsResponseBodyItemsGpuRequired) GetGpuModel() *string {
	return s.GpuModel
}

func (s *DescribeAvailableModelsResponseBodyItemsGpuRequired) SetGpuMinCount(v string) *DescribeAvailableModelsResponseBodyItemsGpuRequired {
	s.GpuMinCount = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItemsGpuRequired) SetGpuModel(v string) *DescribeAvailableModelsResponseBodyItemsGpuRequired {
	s.GpuModel = &v
	return s
}

func (s *DescribeAvailableModelsResponseBodyItemsGpuRequired) Validate() error {
	return dara.Validate(s)
}

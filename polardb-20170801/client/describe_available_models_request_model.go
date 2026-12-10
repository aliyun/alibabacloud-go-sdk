// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAvailableModelsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeployForm(v string) *DescribeAvailableModelsRequest
	GetDeployForm() *string
	SetKubeType(v string) *DescribeAvailableModelsRequest
	GetKubeType() *string
	SetModelName(v string) *DescribeAvailableModelsRequest
	GetModelName() *string
	SetModelType(v string) *DescribeAvailableModelsRequest
	GetModelType() *string
	SetPricingOnly(v bool) *DescribeAvailableModelsRequest
	GetPricingOnly() *bool
	SetRegionId(v string) *DescribeAvailableModelsRequest
	GetRegionId() *string
	SetTuneArch(v string) *DescribeAvailableModelsRequest
	GetTuneArch() *string
}

type DescribeAvailableModelsRequest struct {
	// The deployment form used for filtering. Valid values: shared and dedicated. This parameter is independent of the ModelType asset type.
	//
	// example:
	//
	// dedicated
	DeployForm *string `json:"DeployForm,omitempty" xml:"DeployForm,omitempty"`
	// The Kubernetes cluster type, such as aideploy.
	//
	// example:
	//
	// aideploy
	KubeType *string `json:"KubeType,omitempty" xml:"KubeType,omitempty"`
	// The model name for exact matching. For custom models, you can also query by the registered asset name CustomModelName.
	//
	// example:
	//
	// my-qwen3
	ModelName *string `json:"ModelName,omitempty" xml:"ModelName,omitempty"`
	// The model type. Valid values: custom and public. If this parameter is not specified, all models are returned.
	//
	// example:
	//
	// custom
	ModelType *string `json:"ModelType,omitempty" xml:"ModelType,omitempty"`
	// Specifies whether to query only the pricing catalog. If this parameter is set to true, ModelName must be specified, and ModelType must be set to public or custom. If this parameter is explicitly set to false, the value is passed through as is. If this parameter is omitted, no default value is injected.
	//
	// example:
	//
	// true
	PricingOnly *bool `json:"PricingOnly,omitempty" xml:"PricingOnly,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The model fine-tuning architecture. If this parameter is omitted, the platform uses the default value.
	//
	// example:
	//
	// swift
	TuneArch *string `json:"TuneArch,omitempty" xml:"TuneArch,omitempty"`
}

func (s DescribeAvailableModelsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAvailableModelsRequest) GoString() string {
	return s.String()
}

func (s *DescribeAvailableModelsRequest) GetDeployForm() *string {
	return s.DeployForm
}

func (s *DescribeAvailableModelsRequest) GetKubeType() *string {
	return s.KubeType
}

func (s *DescribeAvailableModelsRequest) GetModelName() *string {
	return s.ModelName
}

func (s *DescribeAvailableModelsRequest) GetModelType() *string {
	return s.ModelType
}

func (s *DescribeAvailableModelsRequest) GetPricingOnly() *bool {
	return s.PricingOnly
}

func (s *DescribeAvailableModelsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeAvailableModelsRequest) GetTuneArch() *string {
	return s.TuneArch
}

func (s *DescribeAvailableModelsRequest) SetDeployForm(v string) *DescribeAvailableModelsRequest {
	s.DeployForm = &v
	return s
}

func (s *DescribeAvailableModelsRequest) SetKubeType(v string) *DescribeAvailableModelsRequest {
	s.KubeType = &v
	return s
}

func (s *DescribeAvailableModelsRequest) SetModelName(v string) *DescribeAvailableModelsRequest {
	s.ModelName = &v
	return s
}

func (s *DescribeAvailableModelsRequest) SetModelType(v string) *DescribeAvailableModelsRequest {
	s.ModelType = &v
	return s
}

func (s *DescribeAvailableModelsRequest) SetPricingOnly(v bool) *DescribeAvailableModelsRequest {
	s.PricingOnly = &v
	return s
}

func (s *DescribeAvailableModelsRequest) SetRegionId(v string) *DescribeAvailableModelsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeAvailableModelsRequest) SetTuneArch(v string) *DescribeAvailableModelsRequest {
	s.TuneArch = &v
	return s
}

func (s *DescribeAvailableModelsRequest) Validate() error {
	return dara.Validate(s)
}

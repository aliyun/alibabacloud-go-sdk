// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyModelServiceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApiKey(v string) *ModifyModelServiceRequest
	GetApiKey() *string
	SetBaseUrl(v string) *ModifyModelServiceRequest
	GetBaseUrl() *string
	SetGwClusterId(v string) *ModifyModelServiceRequest
	GetGwClusterId() *string
	SetInputCostPointsPerMillion(v string) *ModifyModelServiceRequest
	GetInputCostPointsPerMillion() *string
	SetModelCategory(v string) *ModifyModelServiceRequest
	GetModelCategory() *string
	SetModelServiceId(v string) *ModifyModelServiceRequest
	GetModelServiceId() *string
	SetName(v string) *ModifyModelServiceRequest
	GetName() *string
	SetOutputCostPointsPerMillion(v string) *ModifyModelServiceRequest
	GetOutputCostPointsPerMillion() *string
	SetProtocol(v string) *ModifyModelServiceRequest
	GetProtocol() *string
	SetRegionId(v string) *ModifyModelServiceRequest
	GetRegionId() *string
	SetRequestCostPoints(v string) *ModifyModelServiceRequest
	GetRequestCostPoints() *string
}

type ModifyModelServiceRequest struct {
	// The API key of the model service.
	//
	// example:
	//
	// 6c4b1f0317cd4fd7a5b446d3503d**
	ApiKey *string `json:"ApiKey,omitempty" xml:"ApiKey,omitempty"`
	// The address of the upstream service.
	//
	// example:
	//
	// https://dashscope.aliyuncs.com/compatible-mode/v1
	BaseUrl *string `json:"BaseUrl,omitempty" xml:"BaseUrl,omitempty"`
	// The gateway instance ID. You can obtain this ID from the GwClusterId parameter returned by the CreateGateway operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// pg-xxxxxxxxxx
	GwClusterId *string `json:"GwClusterId,omitempty" xml:"GwClusterId,omitempty"`
	// The number of input points.
	//
	// example:
	//
	// 10
	InputCostPointsPerMillion *string `json:"InputCostPointsPerMillion,omitempty" xml:"InputCostPointsPerMillion,omitempty"`
	// The model category.
	//
	// This parameter is required.
	//
	// example:
	//
	// text
	ModelCategory *string `json:"ModelCategory,omitempty" xml:"ModelCategory,omitempty"`
	// The model service ID. You can obtain this ID from the ModelServiceId parameter returned by the CreateModelService operation. This parameter, along with GwClusterId and Name, is used to locate the model service to be modified.
	//
	// This parameter is required.
	//
	// example:
	//
	// ms-xxxxxx
	ModelServiceId *string `json:"ModelServiceId,omitempty" xml:"ModelServiceId,omitempty"`
	// The model service name. This parameter and GwClusterId are used together to locate the model service to be modified. You must specify the current service name of the target service instead of a new service name. This operation does not support renaming the service by using this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// testName
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The number of output points.
	//
	// example:
	//
	// 10
	OutputCostPointsPerMillion *string `json:"OutputCostPointsPerMillion,omitempty" xml:"OutputCostPointsPerMillion,omitempty"`
	// The protocol type. Valid values:
	//
	// 	- **openai**
	//
	// 	- **anthropic**
	//
	// 	- **bailian**
	//
	// 	- **vllm**
	//
	// This parameter is required.
	//
	// example:
	//
	// openai
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The number of requests.
	//
	// example:
	//
	// 10
	RequestCostPoints *string `json:"RequestCostPoints,omitempty" xml:"RequestCostPoints,omitempty"`
}

func (s ModifyModelServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyModelServiceRequest) GoString() string {
	return s.String()
}

func (s *ModifyModelServiceRequest) GetApiKey() *string {
	return s.ApiKey
}

func (s *ModifyModelServiceRequest) GetBaseUrl() *string {
	return s.BaseUrl
}

func (s *ModifyModelServiceRequest) GetGwClusterId() *string {
	return s.GwClusterId
}

func (s *ModifyModelServiceRequest) GetInputCostPointsPerMillion() *string {
	return s.InputCostPointsPerMillion
}

func (s *ModifyModelServiceRequest) GetModelCategory() *string {
	return s.ModelCategory
}

func (s *ModifyModelServiceRequest) GetModelServiceId() *string {
	return s.ModelServiceId
}

func (s *ModifyModelServiceRequest) GetName() *string {
	return s.Name
}

func (s *ModifyModelServiceRequest) GetOutputCostPointsPerMillion() *string {
	return s.OutputCostPointsPerMillion
}

func (s *ModifyModelServiceRequest) GetProtocol() *string {
	return s.Protocol
}

func (s *ModifyModelServiceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyModelServiceRequest) GetRequestCostPoints() *string {
	return s.RequestCostPoints
}

func (s *ModifyModelServiceRequest) SetApiKey(v string) *ModifyModelServiceRequest {
	s.ApiKey = &v
	return s
}

func (s *ModifyModelServiceRequest) SetBaseUrl(v string) *ModifyModelServiceRequest {
	s.BaseUrl = &v
	return s
}

func (s *ModifyModelServiceRequest) SetGwClusterId(v string) *ModifyModelServiceRequest {
	s.GwClusterId = &v
	return s
}

func (s *ModifyModelServiceRequest) SetInputCostPointsPerMillion(v string) *ModifyModelServiceRequest {
	s.InputCostPointsPerMillion = &v
	return s
}

func (s *ModifyModelServiceRequest) SetModelCategory(v string) *ModifyModelServiceRequest {
	s.ModelCategory = &v
	return s
}

func (s *ModifyModelServiceRequest) SetModelServiceId(v string) *ModifyModelServiceRequest {
	s.ModelServiceId = &v
	return s
}

func (s *ModifyModelServiceRequest) SetName(v string) *ModifyModelServiceRequest {
	s.Name = &v
	return s
}

func (s *ModifyModelServiceRequest) SetOutputCostPointsPerMillion(v string) *ModifyModelServiceRequest {
	s.OutputCostPointsPerMillion = &v
	return s
}

func (s *ModifyModelServiceRequest) SetProtocol(v string) *ModifyModelServiceRequest {
	s.Protocol = &v
	return s
}

func (s *ModifyModelServiceRequest) SetRegionId(v string) *ModifyModelServiceRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyModelServiceRequest) SetRequestCostPoints(v string) *ModifyModelServiceRequest {
	s.RequestCostPoints = &v
	return s
}

func (s *ModifyModelServiceRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAiModelCardResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateAiModelCardResponseBody
	GetCode() *string
	SetData(v *CreateAiModelCardResponseBodyData) *CreateAiModelCardResponseBody
	GetData() *CreateAiModelCardResponseBodyData
	SetMessage(v string) *CreateAiModelCardResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateAiModelCardResponseBody
	GetRequestId() *string
}

type CreateAiModelCardResponseBody struct {
	// The response status code.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The model card information returned upon successful creation.
	//
	// example:
	//
	// {"modelCardId":"mc-8c13d2b4f8a1","gatewayId":"gw-8c13d2b4f8a1","modelProvider":"qwen","modelName":"qwen-plus","source":"user","credit":{"type":"fixed","inputCost":1.5,"outputCost":3,"cacheCost":0.5},"features":{"functionCalling":true,"toolChoice":true},"meta":{"maxInputTokens":131072,"maxOutputTokens":8192,"maxTokens":131072,"supportedInputModalities":["text","image"],"supportedOutputModalities":["text"]},"availablePaths":[{"path":"/v1/chat/completions","type":"OpenAICompatible"}],"updateTime":"2026-07-14 18:30:00"}
	Data *CreateAiModelCardResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateAiModelCardResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAiModelCardResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAiModelCardResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateAiModelCardResponseBody) GetData() *CreateAiModelCardResponseBodyData {
	return s.Data
}

func (s *CreateAiModelCardResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateAiModelCardResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAiModelCardResponseBody) SetCode(v string) *CreateAiModelCardResponseBody {
	s.Code = &v
	return s
}

func (s *CreateAiModelCardResponseBody) SetData(v *CreateAiModelCardResponseBodyData) *CreateAiModelCardResponseBody {
	s.Data = v
	return s
}

func (s *CreateAiModelCardResponseBody) SetMessage(v string) *CreateAiModelCardResponseBody {
	s.Message = &v
	return s
}

func (s *CreateAiModelCardResponseBody) SetRequestId(v string) *CreateAiModelCardResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAiModelCardResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAiModelCardResponseBodyData struct {
	// The list of invocation paths supported by the model.
	//
	// example:
	//
	// [{"path":"/v1/chat/completions","type":"OpenAICompatible"}]
	AvailablePaths []*CreateAiModelCardResponseBodyDataAvailablePaths `json:"availablePaths,omitempty" xml:"availablePaths,omitempty" type:"Repeated"`
	// The credit billing information of the model.
	//
	// example:
	//
	// {"type":"fixed","inputCost":1.5,"outputCost":3,"cacheCost":0.5}
	Credit *CreateAiModelCardResponseBodyDataCredit `json:"credit,omitempty" xml:"credit,omitempty" type:"Struct"`
	// The model feature switches.
	//
	// example:
	//
	// {"functionCalling":true,"toolChoice":true}
	Features map[string]interface{} `json:"features,omitempty" xml:"features,omitempty"`
	// The instance ID of the AI gateway to which the model card belongs.
	//
	// example:
	//
	// gw-8c13d2b4f8a1
	GatewayId *string `json:"gatewayId,omitempty" xml:"gatewayId,omitempty"`
	// The token limits and input and output modality information of the model.
	//
	// example:
	//
	// {"maxInputTokens":131072,"maxOutputTokens":8192,"maxTokens":131072,"supportedInputModalities":["text","image"],"supportedOutputModalities":["text"]}
	Meta *CreateAiModelCardResponseBodyDataMeta `json:"meta,omitempty" xml:"meta,omitempty" type:"Struct"`
	// The model card ID.
	//
	// example:
	//
	// mc-8c13d2b4f8a1
	ModelCardId *string `json:"modelCardId,omitempty" xml:"modelCardId,omitempty"`
	// The model name.
	//
	// example:
	//
	// qwen-plus
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// The identifier of the model provider.
	//
	// example:
	//
	// qwen
	ModelProvider *string `json:"modelProvider,omitempty" xml:"modelProvider,omitempty"`
	// The source of the model card. The current value is user.
	//
	// example:
	//
	// user
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The last update time of the model card, in the yyyy-MM-dd HH:mm:ss format.
	//
	// example:
	//
	// 2026-07-14 18:30:00
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s CreateAiModelCardResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateAiModelCardResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateAiModelCardResponseBodyData) GetAvailablePaths() []*CreateAiModelCardResponseBodyDataAvailablePaths {
	return s.AvailablePaths
}

func (s *CreateAiModelCardResponseBodyData) GetCredit() *CreateAiModelCardResponseBodyDataCredit {
	return s.Credit
}

func (s *CreateAiModelCardResponseBodyData) GetFeatures() map[string]interface{} {
	return s.Features
}

func (s *CreateAiModelCardResponseBodyData) GetGatewayId() *string {
	return s.GatewayId
}

func (s *CreateAiModelCardResponseBodyData) GetMeta() *CreateAiModelCardResponseBodyDataMeta {
	return s.Meta
}

func (s *CreateAiModelCardResponseBodyData) GetModelCardId() *string {
	return s.ModelCardId
}

func (s *CreateAiModelCardResponseBodyData) GetModelName() *string {
	return s.ModelName
}

func (s *CreateAiModelCardResponseBodyData) GetModelProvider() *string {
	return s.ModelProvider
}

func (s *CreateAiModelCardResponseBodyData) GetSource() *string {
	return s.Source
}

func (s *CreateAiModelCardResponseBodyData) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *CreateAiModelCardResponseBodyData) SetAvailablePaths(v []*CreateAiModelCardResponseBodyDataAvailablePaths) *CreateAiModelCardResponseBodyData {
	s.AvailablePaths = v
	return s
}

func (s *CreateAiModelCardResponseBodyData) SetCredit(v *CreateAiModelCardResponseBodyDataCredit) *CreateAiModelCardResponseBodyData {
	s.Credit = v
	return s
}

func (s *CreateAiModelCardResponseBodyData) SetFeatures(v map[string]interface{}) *CreateAiModelCardResponseBodyData {
	s.Features = v
	return s
}

func (s *CreateAiModelCardResponseBodyData) SetGatewayId(v string) *CreateAiModelCardResponseBodyData {
	s.GatewayId = &v
	return s
}

func (s *CreateAiModelCardResponseBodyData) SetMeta(v *CreateAiModelCardResponseBodyDataMeta) *CreateAiModelCardResponseBodyData {
	s.Meta = v
	return s
}

func (s *CreateAiModelCardResponseBodyData) SetModelCardId(v string) *CreateAiModelCardResponseBodyData {
	s.ModelCardId = &v
	return s
}

func (s *CreateAiModelCardResponseBodyData) SetModelName(v string) *CreateAiModelCardResponseBodyData {
	s.ModelName = &v
	return s
}

func (s *CreateAiModelCardResponseBodyData) SetModelProvider(v string) *CreateAiModelCardResponseBodyData {
	s.ModelProvider = &v
	return s
}

func (s *CreateAiModelCardResponseBodyData) SetSource(v string) *CreateAiModelCardResponseBodyData {
	s.Source = &v
	return s
}

func (s *CreateAiModelCardResponseBodyData) SetUpdateTime(v string) *CreateAiModelCardResponseBodyData {
	s.UpdateTime = &v
	return s
}

func (s *CreateAiModelCardResponseBodyData) Validate() error {
	if s.AvailablePaths != nil {
		for _, item := range s.AvailablePaths {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Credit != nil {
		if err := s.Credit.Validate(); err != nil {
			return err
		}
	}
	if s.Meta != nil {
		if err := s.Meta.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAiModelCardResponseBodyDataAvailablePaths struct {
	// The model invocation path.
	//
	// example:
	//
	// /v1/chat/completions
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The protocol type corresponding to the path.
	//
	// example:
	//
	// OpenAICompatible
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateAiModelCardResponseBodyDataAvailablePaths) String() string {
	return dara.Prettify(s)
}

func (s CreateAiModelCardResponseBodyDataAvailablePaths) GoString() string {
	return s.String()
}

func (s *CreateAiModelCardResponseBodyDataAvailablePaths) GetPath() *string {
	return s.Path
}

func (s *CreateAiModelCardResponseBodyDataAvailablePaths) GetType() *string {
	return s.Type
}

func (s *CreateAiModelCardResponseBodyDataAvailablePaths) SetPath(v string) *CreateAiModelCardResponseBodyDataAvailablePaths {
	s.Path = &v
	return s
}

func (s *CreateAiModelCardResponseBodyDataAvailablePaths) SetType(v string) *CreateAiModelCardResponseBodyDataAvailablePaths {
	s.Type = &v
	return s
}

func (s *CreateAiModelCardResponseBodyDataAvailablePaths) Validate() error {
	return dara.Validate(s)
}

type CreateAiModelCardResponseBodyDataCredit struct {
	// The cache hit token cost, in Credits per million tokens.
	//
	// example:
	//
	// 0.5
	CacheCost *float32 `json:"cacheCost,omitempty" xml:"cacheCost,omitempty"`
	// The input token cost, in Credits per million tokens.
	//
	// example:
	//
	// 1.5
	InputCost *float32 `json:"inputCost,omitempty" xml:"inputCost,omitempty"`
	// The output token cost, in Credits per million tokens.
	//
	// example:
	//
	// 3
	OutputCost *float32 `json:"outputCost,omitempty" xml:"outputCost,omitempty"`
	// The billing type. The current value is fixed.
	//
	// example:
	//
	// fixed
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateAiModelCardResponseBodyDataCredit) String() string {
	return dara.Prettify(s)
}

func (s CreateAiModelCardResponseBodyDataCredit) GoString() string {
	return s.String()
}

func (s *CreateAiModelCardResponseBodyDataCredit) GetCacheCost() *float32 {
	return s.CacheCost
}

func (s *CreateAiModelCardResponseBodyDataCredit) GetInputCost() *float32 {
	return s.InputCost
}

func (s *CreateAiModelCardResponseBodyDataCredit) GetOutputCost() *float32 {
	return s.OutputCost
}

func (s *CreateAiModelCardResponseBodyDataCredit) GetType() *string {
	return s.Type
}

func (s *CreateAiModelCardResponseBodyDataCredit) SetCacheCost(v float32) *CreateAiModelCardResponseBodyDataCredit {
	s.CacheCost = &v
	return s
}

func (s *CreateAiModelCardResponseBodyDataCredit) SetInputCost(v float32) *CreateAiModelCardResponseBodyDataCredit {
	s.InputCost = &v
	return s
}

func (s *CreateAiModelCardResponseBodyDataCredit) SetOutputCost(v float32) *CreateAiModelCardResponseBodyDataCredit {
	s.OutputCost = &v
	return s
}

func (s *CreateAiModelCardResponseBodyDataCredit) SetType(v string) *CreateAiModelCardResponseBodyDataCredit {
	s.Type = &v
	return s
}

func (s *CreateAiModelCardResponseBodyDataCredit) Validate() error {
	return dara.Validate(s)
}

type CreateAiModelCardResponseBodyDataMeta struct {
	// The maximum number of input tokens supported by the model.
	//
	// example:
	//
	// 131072
	MaxInputTokens *int64 `json:"maxInputTokens,omitempty" xml:"maxInputTokens,omitempty"`
	// The maximum number of output tokens supported by the model.
	//
	// example:
	//
	// 8192
	MaxOutputTokens *int64 `json:"maxOutputTokens,omitempty" xml:"maxOutputTokens,omitempty"`
	// The maximum total number of context tokens supported by the model.
	//
	// example:
	//
	// 131072
	MaxTokens *int64 `json:"maxTokens,omitempty" xml:"maxTokens,omitempty"`
	// The custom metering rules for out-of-catalog models. Both mediaTemplate and usageWeights must be configured.
	MediaMetering *CreateAiModelCardResponseBodyDataMetaMediaMetering `json:"mediaMetering,omitempty" xml:"mediaMetering,omitempty" type:"Struct"`
	// The standard model name of the same provider reused for out-of-catalog models. Use this parameter together with usageWeights. Omit this parameter for standard models.
	//
	// example:
	//
	// wan2.7-image-pro
	MediaTemplate *string `json:"mediaTemplate,omitempty" xml:"mediaTemplate,omitempty"`
	// The list of input modalities supported by the model.
	//
	// example:
	//
	// ["text","image"]
	SupportedInputModalities []*string `json:"supportedInputModalities,omitempty" xml:"supportedInputModalities,omitempty" type:"Repeated"`
	// The list of output modalities supported by the model.
	//
	// example:
	//
	// ["text"]
	SupportedOutputModalities []*string `json:"supportedOutputModalities,omitempty" xml:"supportedOutputModalities,omitempty" type:"Repeated"`
	// The itemized unit prices. The key is the metric name or "metric name:tier", and the value is an integer from 0 to 1,000,000,000,000, in millionths of a Credit.
	//
	// example:
	//
	// {"output_images":500000}
	UsageWeights map[string]*int64 `json:"usageWeights,omitempty" xml:"usageWeights,omitempty"`
}

func (s CreateAiModelCardResponseBodyDataMeta) String() string {
	return dara.Prettify(s)
}

func (s CreateAiModelCardResponseBodyDataMeta) GoString() string {
	return s.String()
}

func (s *CreateAiModelCardResponseBodyDataMeta) GetMaxInputTokens() *int64 {
	return s.MaxInputTokens
}

func (s *CreateAiModelCardResponseBodyDataMeta) GetMaxOutputTokens() *int64 {
	return s.MaxOutputTokens
}

func (s *CreateAiModelCardResponseBodyDataMeta) GetMaxTokens() *int64 {
	return s.MaxTokens
}

func (s *CreateAiModelCardResponseBodyDataMeta) GetMediaMetering() *CreateAiModelCardResponseBodyDataMetaMediaMetering {
	return s.MediaMetering
}

func (s *CreateAiModelCardResponseBodyDataMeta) GetMediaTemplate() *string {
	return s.MediaTemplate
}

func (s *CreateAiModelCardResponseBodyDataMeta) GetSupportedInputModalities() []*string {
	return s.SupportedInputModalities
}

func (s *CreateAiModelCardResponseBodyDataMeta) GetSupportedOutputModalities() []*string {
	return s.SupportedOutputModalities
}

func (s *CreateAiModelCardResponseBodyDataMeta) GetUsageWeights() map[string]*int64 {
	return s.UsageWeights
}

func (s *CreateAiModelCardResponseBodyDataMeta) SetMaxInputTokens(v int64) *CreateAiModelCardResponseBodyDataMeta {
	s.MaxInputTokens = &v
	return s
}

func (s *CreateAiModelCardResponseBodyDataMeta) SetMaxOutputTokens(v int64) *CreateAiModelCardResponseBodyDataMeta {
	s.MaxOutputTokens = &v
	return s
}

func (s *CreateAiModelCardResponseBodyDataMeta) SetMaxTokens(v int64) *CreateAiModelCardResponseBodyDataMeta {
	s.MaxTokens = &v
	return s
}

func (s *CreateAiModelCardResponseBodyDataMeta) SetMediaMetering(v *CreateAiModelCardResponseBodyDataMetaMediaMetering) *CreateAiModelCardResponseBodyDataMeta {
	s.MediaMetering = v
	return s
}

func (s *CreateAiModelCardResponseBodyDataMeta) SetMediaTemplate(v string) *CreateAiModelCardResponseBodyDataMeta {
	s.MediaTemplate = &v
	return s
}

func (s *CreateAiModelCardResponseBodyDataMeta) SetSupportedInputModalities(v []*string) *CreateAiModelCardResponseBodyDataMeta {
	s.SupportedInputModalities = v
	return s
}

func (s *CreateAiModelCardResponseBodyDataMeta) SetSupportedOutputModalities(v []*string) *CreateAiModelCardResponseBodyDataMeta {
	s.SupportedOutputModalities = v
	return s
}

func (s *CreateAiModelCardResponseBodyDataMeta) SetUsageWeights(v map[string]*int64) *CreateAiModelCardResponseBodyDataMeta {
	s.UsageWeights = v
	return s
}

func (s *CreateAiModelCardResponseBodyDataMeta) Validate() error {
	if s.MediaMetering != nil {
		if err := s.MediaMetering.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAiModelCardResponseBodyDataMetaMediaMetering struct {
	// The display name of each metering metric. The key must be consistent with the metric name in dimensions.
	//
	// example:
	//
	// {"pages":"页数"}
	Labels map[string]*string `json:"labels,omitempty" xml:"labels,omitempty"`
	// The custom usage extraction rules. Submit a JSON object and retain the original field names and nested structure of the rules. The strategy field specifies the reservation method. The dimensions field defines the actual usage as actual and the on-demand estimated usage as estimate based on metrics. For fixed reservation, use fixed_micros, in millionths of a Credit.
	//
	// example:
	//
	// {"strategy":"fixed","fixed_micros":1000000,"dimensions":{"pages":{"actual":{"op":"count","path":"output.pages"}}}}
	Program map[string]interface{} `json:"program,omitempty" xml:"program,omitempty"`
	// The custom pricing tiers. Omit this parameter if no tiers are defined.
	Tiers []*string `json:"tiers,omitempty" xml:"tiers,omitempty" type:"Repeated"`
	// The pricing unit of each metering metric. The key must be consistent with the metric name in dimensions.
	//
	// example:
	//
	// {"pages":"页"}
	Units map[string]*string `json:"units,omitempty" xml:"units,omitempty"`
}

func (s CreateAiModelCardResponseBodyDataMetaMediaMetering) String() string {
	return dara.Prettify(s)
}

func (s CreateAiModelCardResponseBodyDataMetaMediaMetering) GoString() string {
	return s.String()
}

func (s *CreateAiModelCardResponseBodyDataMetaMediaMetering) GetLabels() map[string]*string {
	return s.Labels
}

func (s *CreateAiModelCardResponseBodyDataMetaMediaMetering) GetProgram() map[string]interface{} {
	return s.Program
}

func (s *CreateAiModelCardResponseBodyDataMetaMediaMetering) GetTiers() []*string {
	return s.Tiers
}

func (s *CreateAiModelCardResponseBodyDataMetaMediaMetering) GetUnits() map[string]*string {
	return s.Units
}

func (s *CreateAiModelCardResponseBodyDataMetaMediaMetering) SetLabels(v map[string]*string) *CreateAiModelCardResponseBodyDataMetaMediaMetering {
	s.Labels = v
	return s
}

func (s *CreateAiModelCardResponseBodyDataMetaMediaMetering) SetProgram(v map[string]interface{}) *CreateAiModelCardResponseBodyDataMetaMediaMetering {
	s.Program = v
	return s
}

func (s *CreateAiModelCardResponseBodyDataMetaMediaMetering) SetTiers(v []*string) *CreateAiModelCardResponseBodyDataMetaMediaMetering {
	s.Tiers = v
	return s
}

func (s *CreateAiModelCardResponseBodyDataMetaMediaMetering) SetUnits(v map[string]*string) *CreateAiModelCardResponseBodyDataMetaMediaMetering {
	s.Units = v
	return s
}

func (s *CreateAiModelCardResponseBodyDataMetaMediaMetering) Validate() error {
	return dara.Validate(s)
}

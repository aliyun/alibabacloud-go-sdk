// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListModelCardsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListModelCardsResponseBody
	GetCode() *string
	SetData(v []*ListModelCardsResponseBodyData) *ListModelCardsResponseBody
	GetData() []*ListModelCardsResponseBodyData
	SetMessage(v string) *ListModelCardsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListModelCardsResponseBody
	GetRequestId() *string
}

type ListModelCardsResponseBody struct {
	// The response status code. Returns Ok when the request is successful.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The response data, which contains the list of model cards.
	Data []*ListModelCardsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The response message, used to describe the request processing result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID used to track the call.
	//
	// example:
	//
	// 393E2630-DBE7-5221-AB35-9E740675491A
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListModelCardsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListModelCardsResponseBody) GoString() string {
	return s.String()
}

func (s *ListModelCardsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListModelCardsResponseBody) GetData() []*ListModelCardsResponseBodyData {
	return s.Data
}

func (s *ListModelCardsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListModelCardsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListModelCardsResponseBody) SetCode(v string) *ListModelCardsResponseBody {
	s.Code = &v
	return s
}

func (s *ListModelCardsResponseBody) SetData(v []*ListModelCardsResponseBodyData) *ListModelCardsResponseBody {
	s.Data = v
	return s
}

func (s *ListModelCardsResponseBody) SetMessage(v string) *ListModelCardsResponseBody {
	s.Message = &v
	return s
}

func (s *ListModelCardsResponseBody) SetRequestId(v string) *ListModelCardsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListModelCardsResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListModelCardsResponseBodyData struct {
	// The list of availablePaths for the model card. Each element consists of the path and type members. The API definition does not specify the criteria for availability.
	AvailablePaths []*ListModelCardsResponseBodyDataAvailablePaths `json:"availablePaths,omitempty" xml:"availablePaths,omitempty" type:"Repeated"`
	// The endpoint declaration version. A value of default or 1 follows the original rules, and 2 uses the confirmed invocation method.
	//
	// example:
	//
	// 2
	EndpointSchemaVersion *int32 `json:"endpointSchemaVersion,omitempty" xml:"endpointSchemaVersion,omitempty"`
	// The feature configuration of the model card. This is a key-value pair mapping structure. The set of keys is not declared in the API definition.
	//
	// example:
	//
	// {"functionCall":true}
	Features map[string]interface{} `json:"features,omitempty" xml:"features,omitempty"`
	// The read-only pricing template. Omitted when no matching metering template is found.
	MediaPricing *ListModelCardsResponseBodyDataMediaPricing `json:"mediaPricing,omitempty" xml:"mediaPricing,omitempty" type:"Struct"`
	// The metadata container of the model card. The API definition in this document only declares the description member.
	Meta *ListModelCardsResponseBodyDataMeta `json:"meta,omitempty" xml:"meta,omitempty" type:"Struct"`
	// The model name, such as qwen-plus.
	//
	// example:
	//
	// qwen-plus
	ModelName *string `json:"modelName,omitempty" xml:"modelName,omitempty"`
	// Deprecated
	//
	// The pricing information of the model card. This is a key-value pair mapping structure. The set of keys and billing criteria are not declared in the API definition.
	//
	// example:
	//
	// {"input":0.004,"output":0.012}
	Pricing map[string]interface{} `json:"pricing,omitempty" xml:"pricing,omitempty"`
	// The default credits unit price per million tokens, grouped by CNY and USD. The unit price for a new model card is previewed in this currency only when modelCardDualCurrencyPricingEnabled returned by GetGateway is true and modelCardDefaultCurrency is present. Unquoted items are omitted, and 0 indicates free.
	PricingPerMillionTokens map[string]*DataPricingPerMillionTokensValue `json:"pricingPerMillionTokens,omitempty" xml:"pricingPerMillionTokens,omitempty"`
	// The model provider identifier corresponding to the model card.
	//
	// example:
	//
	// qwen
	Provider *string `json:"provider,omitempty" xml:"provider,omitempty"`
	// The list of snapshots for the model card. The array items are mapping structures with undeclared members. The API definition does not specify the snapshot content and generation rules.
	Snapshots []map[string]interface{} `json:"snapshots,omitempty" xml:"snapshots,omitempty" type:"Repeated"`
	// The source identifier of the model card. The set of valid values is not declared in the API definition.
	//
	// example:
	//
	// user
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s ListModelCardsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListModelCardsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListModelCardsResponseBodyData) GetAvailablePaths() []*ListModelCardsResponseBodyDataAvailablePaths {
	return s.AvailablePaths
}

func (s *ListModelCardsResponseBodyData) GetEndpointSchemaVersion() *int32 {
	return s.EndpointSchemaVersion
}

func (s *ListModelCardsResponseBodyData) GetFeatures() map[string]interface{} {
	return s.Features
}

func (s *ListModelCardsResponseBodyData) GetMediaPricing() *ListModelCardsResponseBodyDataMediaPricing {
	return s.MediaPricing
}

func (s *ListModelCardsResponseBodyData) GetMeta() *ListModelCardsResponseBodyDataMeta {
	return s.Meta
}

func (s *ListModelCardsResponseBodyData) GetModelName() *string {
	return s.ModelName
}

func (s *ListModelCardsResponseBodyData) GetPricing() map[string]interface{} {
	return s.Pricing
}

func (s *ListModelCardsResponseBodyData) GetPricingPerMillionTokens() map[string]*DataPricingPerMillionTokensValue {
	return s.PricingPerMillionTokens
}

func (s *ListModelCardsResponseBodyData) GetProvider() *string {
	return s.Provider
}

func (s *ListModelCardsResponseBodyData) GetSnapshots() []map[string]interface{} {
	return s.Snapshots
}

func (s *ListModelCardsResponseBodyData) GetSource() *string {
	return s.Source
}

func (s *ListModelCardsResponseBodyData) SetAvailablePaths(v []*ListModelCardsResponseBodyDataAvailablePaths) *ListModelCardsResponseBodyData {
	s.AvailablePaths = v
	return s
}

func (s *ListModelCardsResponseBodyData) SetEndpointSchemaVersion(v int32) *ListModelCardsResponseBodyData {
	s.EndpointSchemaVersion = &v
	return s
}

func (s *ListModelCardsResponseBodyData) SetFeatures(v map[string]interface{}) *ListModelCardsResponseBodyData {
	s.Features = v
	return s
}

func (s *ListModelCardsResponseBodyData) SetMediaPricing(v *ListModelCardsResponseBodyDataMediaPricing) *ListModelCardsResponseBodyData {
	s.MediaPricing = v
	return s
}

func (s *ListModelCardsResponseBodyData) SetMeta(v *ListModelCardsResponseBodyDataMeta) *ListModelCardsResponseBodyData {
	s.Meta = v
	return s
}

func (s *ListModelCardsResponseBodyData) SetModelName(v string) *ListModelCardsResponseBodyData {
	s.ModelName = &v
	return s
}

func (s *ListModelCardsResponseBodyData) SetPricing(v map[string]interface{}) *ListModelCardsResponseBodyData {
	s.Pricing = v
	return s
}

func (s *ListModelCardsResponseBodyData) SetPricingPerMillionTokens(v map[string]*DataPricingPerMillionTokensValue) *ListModelCardsResponseBodyData {
	s.PricingPerMillionTokens = v
	return s
}

func (s *ListModelCardsResponseBodyData) SetProvider(v string) *ListModelCardsResponseBodyData {
	s.Provider = &v
	return s
}

func (s *ListModelCardsResponseBodyData) SetSnapshots(v []map[string]interface{}) *ListModelCardsResponseBodyData {
	s.Snapshots = v
	return s
}

func (s *ListModelCardsResponseBodyData) SetSource(v string) *ListModelCardsResponseBodyData {
	s.Source = &v
	return s
}

func (s *ListModelCardsResponseBodyData) Validate() error {
	if s.AvailablePaths != nil {
		for _, item := range s.AvailablePaths {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.MediaPricing != nil {
		if err := s.MediaPricing.Validate(); err != nil {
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

type ListModelCardsResponseBodyDataAvailablePaths struct {
	// Specify /v1/chat/completions only during the conversion of new Messages.
	//
	// example:
	//
	// /v1/chat/completions
	ConvertTo *string `json:"convertTo,omitempty" xml:"convertTo,omitempty"`
	// The request path of the API.
	//
	// example:
	//
	// /v1/chat/completions
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The type identifier of this availablePaths record. The set of valid values is not declared in the API definition.
	//
	// example:
	//
	// OpenAICompatible
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListModelCardsResponseBodyDataAvailablePaths) String() string {
	return dara.Prettify(s)
}

func (s ListModelCardsResponseBodyDataAvailablePaths) GoString() string {
	return s.String()
}

func (s *ListModelCardsResponseBodyDataAvailablePaths) GetConvertTo() *string {
	return s.ConvertTo
}

func (s *ListModelCardsResponseBodyDataAvailablePaths) GetPath() *string {
	return s.Path
}

func (s *ListModelCardsResponseBodyDataAvailablePaths) GetType() *string {
	return s.Type
}

func (s *ListModelCardsResponseBodyDataAvailablePaths) SetConvertTo(v string) *ListModelCardsResponseBodyDataAvailablePaths {
	s.ConvertTo = &v
	return s
}

func (s *ListModelCardsResponseBodyDataAvailablePaths) SetPath(v string) *ListModelCardsResponseBodyDataAvailablePaths {
	s.Path = &v
	return s
}

func (s *ListModelCardsResponseBodyDataAvailablePaths) SetType(v string) *ListModelCardsResponseBodyDataAvailablePaths {
	s.Type = &v
	return s
}

func (s *ListModelCardsResponseBodyDataAvailablePaths) Validate() error {
	return dara.Validate(s)
}

type ListModelCardsResponseBodyDataMediaPricing struct {
	// Divides the extracted usage by the corresponding divisor to obtain the billable quantity used to calculate credits. The default value is 1.
	Divisors map[string]*int64 `json:"divisors,omitempty" xml:"divisors,omitempty"`
	// The model type corresponding to the template. Valid values: image, video, audio, and text.
	//
	// example:
	//
	// image
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The display names of the metrics.
	Labels map[string]*string `json:"labels,omitempty" xml:"labels,omitempty"`
	// The key is the metric name used when configuring usageWeights, and the value is the usage field path or extraction method.
	//
	// example:
	//
	// {"output_images":"image_count"}
	Metrics map[string]*string `json:"metrics,omitempty" xml:"metrics,omitempty"`
	// Valid values: sync for synchronous, async for asynchronous, and both for both modes. The actual available modes depend on the published endpoints.
	//
	// example:
	//
	// sync
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The template description.
	//
	// example:
	//
	// Billed by the number of generated images
	Note *string `json:"note,omitempty" xml:"note,omitempty"`
	// The source description of the usage or tiers.
	//
	// example:
	//
	// {"output_images":"usage.image_count"}
	Sources map[string]*string `json:"sources,omitempty" xml:"sources,omitempty"`
	// When tiers exist, metric name:tier is used as the unit price key, preserving the original case. When no tiers exist, only the metric name is used.
	Tiers []*string `json:"tiers,omitempty" xml:"tiers,omitempty" type:"Repeated"`
	// The pricing units of the metrics.
	Units map[string]*string `json:"units,omitempty" xml:"units,omitempty"`
}

func (s ListModelCardsResponseBodyDataMediaPricing) String() string {
	return dara.Prettify(s)
}

func (s ListModelCardsResponseBodyDataMediaPricing) GoString() string {
	return s.String()
}

func (s *ListModelCardsResponseBodyDataMediaPricing) GetDivisors() map[string]*int64 {
	return s.Divisors
}

func (s *ListModelCardsResponseBodyDataMediaPricing) GetKind() *string {
	return s.Kind
}

func (s *ListModelCardsResponseBodyDataMediaPricing) GetLabels() map[string]*string {
	return s.Labels
}

func (s *ListModelCardsResponseBodyDataMediaPricing) GetMetrics() map[string]*string {
	return s.Metrics
}

func (s *ListModelCardsResponseBodyDataMediaPricing) GetMode() *string {
	return s.Mode
}

func (s *ListModelCardsResponseBodyDataMediaPricing) GetNote() *string {
	return s.Note
}

func (s *ListModelCardsResponseBodyDataMediaPricing) GetSources() map[string]*string {
	return s.Sources
}

func (s *ListModelCardsResponseBodyDataMediaPricing) GetTiers() []*string {
	return s.Tiers
}

func (s *ListModelCardsResponseBodyDataMediaPricing) GetUnits() map[string]*string {
	return s.Units
}

func (s *ListModelCardsResponseBodyDataMediaPricing) SetDivisors(v map[string]*int64) *ListModelCardsResponseBodyDataMediaPricing {
	s.Divisors = v
	return s
}

func (s *ListModelCardsResponseBodyDataMediaPricing) SetKind(v string) *ListModelCardsResponseBodyDataMediaPricing {
	s.Kind = &v
	return s
}

func (s *ListModelCardsResponseBodyDataMediaPricing) SetLabels(v map[string]*string) *ListModelCardsResponseBodyDataMediaPricing {
	s.Labels = v
	return s
}

func (s *ListModelCardsResponseBodyDataMediaPricing) SetMetrics(v map[string]*string) *ListModelCardsResponseBodyDataMediaPricing {
	s.Metrics = v
	return s
}

func (s *ListModelCardsResponseBodyDataMediaPricing) SetMode(v string) *ListModelCardsResponseBodyDataMediaPricing {
	s.Mode = &v
	return s
}

func (s *ListModelCardsResponseBodyDataMediaPricing) SetNote(v string) *ListModelCardsResponseBodyDataMediaPricing {
	s.Note = &v
	return s
}

func (s *ListModelCardsResponseBodyDataMediaPricing) SetSources(v map[string]*string) *ListModelCardsResponseBodyDataMediaPricing {
	s.Sources = v
	return s
}

func (s *ListModelCardsResponseBodyDataMediaPricing) SetTiers(v []*string) *ListModelCardsResponseBodyDataMediaPricing {
	s.Tiers = v
	return s
}

func (s *ListModelCardsResponseBodyDataMediaPricing) SetUnits(v map[string]*string) *ListModelCardsResponseBodyDataMediaPricing {
	s.Units = v
	return s
}

func (s *ListModelCardsResponseBodyDataMediaPricing) Validate() error {
	return dara.Validate(s)
}

type ListModelCardsResponseBodyDataMeta struct {
	// The description text of the model card.
	//
	// example:
	//
	// Sample description text for this model card
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
}

func (s ListModelCardsResponseBodyDataMeta) String() string {
	return dara.Prettify(s)
}

func (s ListModelCardsResponseBodyDataMeta) GoString() string {
	return s.String()
}

func (s *ListModelCardsResponseBodyDataMeta) GetDescription() *string {
	return s.Description
}

func (s *ListModelCardsResponseBodyDataMeta) SetDescription(v string) *ListModelCardsResponseBodyDataMeta {
	s.Description = &v
	return s
}

func (s *ListModelCardsResponseBodyDataMeta) Validate() error {
	return dara.Validate(s)
}

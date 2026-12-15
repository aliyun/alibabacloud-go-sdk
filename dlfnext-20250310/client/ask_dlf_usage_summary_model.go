// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAskDlfUsageSummary interface {
	dara.Model
	String() string
	GoString() string
	SetDataAsOf(v int64) *AskDlfUsageSummary
	GetDataAsOf() *int64
	SetGroups(v []*AskDlfUsageSummaryGroups) *AskDlfUsageSummary
	GetGroups() []*AskDlfUsageSummaryGroups
}

type AskDlfUsageSummary struct {
	// The time of this query, in UNIX milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1796227200000
	DataAsOf *int64 `json:"dataAsOf,omitempty" xml:"dataAsOf,omitempty"`
	// The grouping details of the confirmed usage.
	//
	// This parameter is required.
	Groups []*AskDlfUsageSummaryGroups `json:"groups,omitempty" xml:"groups,omitempty" type:"Repeated"`
}

func (s AskDlfUsageSummary) String() string {
	return dara.Prettify(s)
}

func (s AskDlfUsageSummary) GoString() string {
	return s.String()
}

func (s *AskDlfUsageSummary) GetDataAsOf() *int64 {
	return s.DataAsOf
}

func (s *AskDlfUsageSummary) GetGroups() []*AskDlfUsageSummaryGroups {
	return s.Groups
}

func (s *AskDlfUsageSummary) SetDataAsOf(v int64) *AskDlfUsageSummary {
	s.DataAsOf = &v
	return s
}

func (s *AskDlfUsageSummary) SetGroups(v []*AskDlfUsageSummaryGroups) *AskDlfUsageSummary {
	s.Groups = v
	return s
}

func (s *AskDlfUsageSummary) Validate() error {
	if s.Groups != nil {
		for _, item := range s.Groups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AskDlfUsageSummaryGroups struct {
	// The number of cache creation input tokens, as a decimal integer string. This field can be empty if unknown.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 0
	CacheCreationTokens *string `json:"cacheCreationTokens,omitempty" xml:"cacheCreationTokens,omitempty"`
	// The cache mode.
	//
	// example:
	//
	// IMPLICIT
	CacheMode *string `json:"cacheMode,omitempty" xml:"cacheMode,omitempty"`
	// The number of cache hit input tokens, as a decimal integer string. This field can be empty if unknown.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 256
	CachedTokens *string `json:"cachedTokens,omitempty" xml:"cachedTokens,omitempty"`
	// The calendar day in UTC+8 when grouped by day, in the YYYY-MM-DD format.
	//
	// example:
	//
	// 2026-12-02
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The deployment scope of Model Studio.
	//
	// example:
	//
	// MAINLAND_CHINA
	DeploymentScope *string `json:"deploymentScope,omitempty" xml:"deploymentScope,omitempty"`
	// The number of image input tokens, as a decimal integer string. This field can be empty if unknown.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 0
	ImageTokens *string `json:"imageTokens,omitempty" xml:"imageTokens,omitempty"`
	// The input volume range for a single call.
	//
	// example:
	//
	// 0_TO_1M
	InputTier *string `json:"inputTier,omitempty" xml:"inputTier,omitempty"`
	// The total number of input tokens, as a decimal integer string. This field can be empty if unknown.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 1024
	InputTokens *string `json:"inputTokens,omitempty" xml:"inputTokens,omitempty"`
	// The model name in the response. If omitted, the requested model name is used.
	//
	// example:
	//
	// qwen3.8-max
	Model *string `json:"model,omitempty" xml:"model,omitempty"`
	// The number of output tokens, as a decimal integer string. This field can be empty if unknown.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 128
	OutputTokens *string `json:"outputTokens,omitempty" xml:"outputTokens,omitempty"`
	// The protocol used for the call.
	//
	// example:
	//
	// CHAT
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The region of the Model Studio service.
	//
	// example:
	//
	// cn-beijing
	ProviderRegion *string `json:"providerRegion,omitempty" xml:"providerRegion,omitempty"`
	// The number of regular input tokens, as a decimal integer string. This field can be empty if unknown.
	//
	// example:
	//
	// 768
	RegularInputTokens *string `json:"regularInputTokens,omitempty" xml:"regularInputTokens,omitempty"`
	// The number of confirmed calls for this group, as a decimal integer string.
	//
	// example:
	//
	// 1
	RequestCount *string `json:"requestCount,omitempty" xml:"requestCount,omitempty"`
	// The service source that uses Model Studio.
	//
	// example:
	//
	// MORAX
	SourceSystem *string `json:"sourceSystem,omitempty" xml:"sourceSystem,omitempty"`
	// The number of text input tokens, as a decimal integer string. This field can be empty if unknown.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 1024
	TextTokens *string `json:"textTokens,omitempty" xml:"textTokens,omitempty"`
	// The usage scenario returned when grouped by scenario, or UNCLASSIFIED if unclassified.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// CHAT
	UsageScene *string `json:"usageScene,omitempty" xml:"usageScene,omitempty"`
}

func (s AskDlfUsageSummaryGroups) String() string {
	return dara.Prettify(s)
}

func (s AskDlfUsageSummaryGroups) GoString() string {
	return s.String()
}

func (s *AskDlfUsageSummaryGroups) GetCacheCreationTokens() *string {
	return s.CacheCreationTokens
}

func (s *AskDlfUsageSummaryGroups) GetCacheMode() *string {
	return s.CacheMode
}

func (s *AskDlfUsageSummaryGroups) GetCachedTokens() *string {
	return s.CachedTokens
}

func (s *AskDlfUsageSummaryGroups) GetDate() *string {
	return s.Date
}

func (s *AskDlfUsageSummaryGroups) GetDeploymentScope() *string {
	return s.DeploymentScope
}

func (s *AskDlfUsageSummaryGroups) GetImageTokens() *string {
	return s.ImageTokens
}

func (s *AskDlfUsageSummaryGroups) GetInputTier() *string {
	return s.InputTier
}

func (s *AskDlfUsageSummaryGroups) GetInputTokens() *string {
	return s.InputTokens
}

func (s *AskDlfUsageSummaryGroups) GetModel() *string {
	return s.Model
}

func (s *AskDlfUsageSummaryGroups) GetOutputTokens() *string {
	return s.OutputTokens
}

func (s *AskDlfUsageSummaryGroups) GetProtocol() *string {
	return s.Protocol
}

func (s *AskDlfUsageSummaryGroups) GetProviderRegion() *string {
	return s.ProviderRegion
}

func (s *AskDlfUsageSummaryGroups) GetRegularInputTokens() *string {
	return s.RegularInputTokens
}

func (s *AskDlfUsageSummaryGroups) GetRequestCount() *string {
	return s.RequestCount
}

func (s *AskDlfUsageSummaryGroups) GetSourceSystem() *string {
	return s.SourceSystem
}

func (s *AskDlfUsageSummaryGroups) GetTextTokens() *string {
	return s.TextTokens
}

func (s *AskDlfUsageSummaryGroups) GetUsageScene() *string {
	return s.UsageScene
}

func (s *AskDlfUsageSummaryGroups) SetCacheCreationTokens(v string) *AskDlfUsageSummaryGroups {
	s.CacheCreationTokens = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetCacheMode(v string) *AskDlfUsageSummaryGroups {
	s.CacheMode = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetCachedTokens(v string) *AskDlfUsageSummaryGroups {
	s.CachedTokens = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetDate(v string) *AskDlfUsageSummaryGroups {
	s.Date = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetDeploymentScope(v string) *AskDlfUsageSummaryGroups {
	s.DeploymentScope = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetImageTokens(v string) *AskDlfUsageSummaryGroups {
	s.ImageTokens = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetInputTier(v string) *AskDlfUsageSummaryGroups {
	s.InputTier = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetInputTokens(v string) *AskDlfUsageSummaryGroups {
	s.InputTokens = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetModel(v string) *AskDlfUsageSummaryGroups {
	s.Model = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetOutputTokens(v string) *AskDlfUsageSummaryGroups {
	s.OutputTokens = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetProtocol(v string) *AskDlfUsageSummaryGroups {
	s.Protocol = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetProviderRegion(v string) *AskDlfUsageSummaryGroups {
	s.ProviderRegion = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetRegularInputTokens(v string) *AskDlfUsageSummaryGroups {
	s.RegularInputTokens = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetRequestCount(v string) *AskDlfUsageSummaryGroups {
	s.RequestCount = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetSourceSystem(v string) *AskDlfUsageSummaryGroups {
	s.SourceSystem = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetTextTokens(v string) *AskDlfUsageSummaryGroups {
	s.TextTokens = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) SetUsageScene(v string) *AskDlfUsageSummaryGroups {
	s.UsageScene = &v
	return s
}

func (s *AskDlfUsageSummaryGroups) Validate() error {
	return dara.Validate(s)
}

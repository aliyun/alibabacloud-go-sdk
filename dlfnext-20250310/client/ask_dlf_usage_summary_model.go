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
	// 本次查询时间，Unix 毫秒。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1796227200000
	DataAsOf *int64 `json:"dataAsOf,omitempty" xml:"dataAsOf,omitempty"`
	// 已确认用量的分组明细。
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
	// 缓存写入输入 Token，十进制整数字符串。未知时可为空。
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 0
	CacheCreationTokens *string `json:"cacheCreationTokens,omitempty" xml:"cacheCreationTokens,omitempty"`
	// 缓存模式。
	//
	// example:
	//
	// IMPLICIT
	CacheMode *string `json:"cacheMode,omitempty" xml:"cacheMode,omitempty"`
	// 缓存命中输入 Token，十进制整数字符串。未知时可为空。
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 256
	CachedTokens *string `json:"cachedTokens,omitempty" xml:"cachedTokens,omitempty"`
	// 按日分组时返回 UTC+8 的自然日，格式为 YYYY-MM-DD。
	//
	// example:
	//
	// 2026-12-02
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// 百炼部署范围。
	//
	// example:
	//
	// MAINLAND_CHINA
	DeploymentScope *string `json:"deploymentScope,omitempty" xml:"deploymentScope,omitempty"`
	// 图像输入 Token，十进制整数字符串。未知时可为空。
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 0
	ImageTokens *string `json:"imageTokens,omitempty" xml:"imageTokens,omitempty"`
	// 单次调用的输入量区间。
	//
	// example:
	//
	// 0_TO_1M
	InputTier *string `json:"inputTier,omitempty" xml:"inputTier,omitempty"`
	// 总输入 Token，十进制整数字符串。未知时可为空。
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 1024
	InputTokens *string `json:"inputTokens,omitempty" xml:"inputTokens,omitempty"`
	// 回包模型名，缺省时使用请求模型名。
	//
	// example:
	//
	// qwen3.8-max
	Model *string `json:"model,omitempty" xml:"model,omitempty"`
	// 输出 Token，十进制整数字符串。未知时可为空。
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 128
	OutputTokens *string `json:"outputTokens,omitempty" xml:"outputTokens,omitempty"`
	// 调用协议。
	//
	// example:
	//
	// CHAT
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// 百炼服务地域。
	//
	// example:
	//
	// cn-beijing
	ProviderRegion *string `json:"providerRegion,omitempty" xml:"providerRegion,omitempty"`
	// 普通输入 Token，十进制整数字符串，未知时可为空。
	//
	// example:
	//
	// 768
	RegularInputTokens *string `json:"regularInputTokens,omitempty" xml:"regularInputTokens,omitempty"`
	// 此分组的确认调用次数，十进制整数字符串。
	//
	// example:
	//
	// 1
	RequestCount *string `json:"requestCount,omitempty" xml:"requestCount,omitempty"`
	// 使用百炼的服务来源。
	//
	// example:
	//
	// MORAX
	SourceSystem *string `json:"sourceSystem,omitempty" xml:"sourceSystem,omitempty"`
	// 文本输入 Token，十进制整数字符串。未知时可为空。
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 1024
	TextTokens *string `json:"textTokens,omitempty" xml:"textTokens,omitempty"`
	// 按场景分组时返回业务场景，未分类返回 UNCLASSIFIED。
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

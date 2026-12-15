// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iWebFetchShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentName(v string) *WebFetchShrinkRequest
	GetAgentName() *string
	SetIncludeScreenshot(v bool) *WebFetchShrinkRequest
	GetIncludeScreenshot() *bool
	SetOutputFormat(v string) *WebFetchShrinkRequest
	GetOutputFormat() *string
	SetRegionId(v string) *WebFetchShrinkRequest
	GetRegionId() *string
	SetReservedShrink(v string) *WebFetchShrinkRequest
	GetReservedShrink() *string
	SetUrl(v string) *WebFetchShrinkRequest
	GetUrl() *string
}

type WebFetchShrinkRequest struct {
	// The name of the agent.
	//
	// example:
	//
	// codex
	AgentName *string `json:"AgentName,omitempty" xml:"AgentName,omitempty"`
	// Specifies whether to return a screenshot of the web page. Default value: false. If you set this parameter to true to obtain a web page screenshot, you can read the screenshot by using ScreenshotBase64.
	//
	// example:
	//
	// true
	IncludeScreenshot *bool `json:"IncludeScreenshot,omitempty" xml:"IncludeScreenshot,omitempty"`
	// The output format. Valid values:
	//
	// - **markdown**: Markdown format
	//
	// - **html**: HTML format
	//
	// - **text**: plain text format
	//
	// example:
	//
	// markdown
	OutputFormat *string `json:"OutputFormat,omitempty" xml:"OutputFormat,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// Reserved. You do not need to specify this parameter.
	//
	// example:
	//
	// {}
	ReservedShrink *string `json:"Reserved,omitempty" xml:"Reserved,omitempty"`
	// The URL of the target web page to fetch.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://xxx/projects/spring-boot
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s WebFetchShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s WebFetchShrinkRequest) GoString() string {
	return s.String()
}

func (s *WebFetchShrinkRequest) GetAgentName() *string {
	return s.AgentName
}

func (s *WebFetchShrinkRequest) GetIncludeScreenshot() *bool {
	return s.IncludeScreenshot
}

func (s *WebFetchShrinkRequest) GetOutputFormat() *string {
	return s.OutputFormat
}

func (s *WebFetchShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *WebFetchShrinkRequest) GetReservedShrink() *string {
	return s.ReservedShrink
}

func (s *WebFetchShrinkRequest) GetUrl() *string {
	return s.Url
}

func (s *WebFetchShrinkRequest) SetAgentName(v string) *WebFetchShrinkRequest {
	s.AgentName = &v
	return s
}

func (s *WebFetchShrinkRequest) SetIncludeScreenshot(v bool) *WebFetchShrinkRequest {
	s.IncludeScreenshot = &v
	return s
}

func (s *WebFetchShrinkRequest) SetOutputFormat(v string) *WebFetchShrinkRequest {
	s.OutputFormat = &v
	return s
}

func (s *WebFetchShrinkRequest) SetRegionId(v string) *WebFetchShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *WebFetchShrinkRequest) SetReservedShrink(v string) *WebFetchShrinkRequest {
	s.ReservedShrink = &v
	return s
}

func (s *WebFetchShrinkRequest) SetUrl(v string) *WebFetchShrinkRequest {
	s.Url = &v
	return s
}

func (s *WebFetchShrinkRequest) Validate() error {
	return dara.Validate(s)
}

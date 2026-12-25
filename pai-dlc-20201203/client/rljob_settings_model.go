// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLJobSettings interface {
	dara.Model
	String() string
	GoString() string
	SetAdvancedSettings(v map[string]interface{}) *RLJobSettings
	GetAdvancedSettings() map[string]interface{}
	SetBusinessUserId(v string) *RLJobSettings
	GetBusinessUserId() *string
	SetCaller(v string) *RLJobSettings
	GetCaller() *string
	SetEnableRDMA(v bool) *RLJobSettings
	GetEnableRDMA() *bool
	SetPipelineId(v string) *RLJobSettings
	GetPipelineId() *string
	SetTags(v map[string]*string) *RLJobSettings
	GetTags() map[string]*string
}

type RLJobSettings struct {
	// 沿用 DLC 的高级设置键值约定；运行时值须为字符串且键不能为空，具体选项是否生效取决于运行环境支持。
	//
	// example:
	//
	// {"EnableDinD":"true"}
	AdvancedSettings map[string]interface{} `json:"AdvancedSettings,omitempty" xml:"AdvancedSettings,omitempty"`
	// 作业关联用户 ID，沿用 DLC 的受信调用方规则。
	//
	// example:
	//
	// 166924
	BusinessUserId *string `json:"BusinessUserId,omitempty" xml:"BusinessUserId,omitempty"`
	// 调用方标识，与 DLC Settings.Caller 一致。
	//
	// example:
	//
	// pai-cli
	Caller *string `json:"Caller,omitempty" xml:"Caller,omitempty"`
	// 沿用 DLC 的 RDMA 配置，是否生效取决于配额和运行环境。
	//
	// example:
	//
	// true
	EnableRDMA *bool `json:"EnableRDMA,omitempty" xml:"EnableRDMA,omitempty"`
	// 工作流 ID，与 DLC Settings.PipelineId 一致。
	//
	// example:
	//
	// pid-123456
	PipelineId *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	// DLC 作业标签，场景使用 rls.scene。
	//
	// example:
	//
	// {"rls.scene":"code-rl"}
	Tags map[string]*string `json:"Tags,omitempty" xml:"Tags,omitempty"`
}

func (s RLJobSettings) String() string {
	return dara.Prettify(s)
}

func (s RLJobSettings) GoString() string {
	return s.String()
}

func (s *RLJobSettings) GetAdvancedSettings() map[string]interface{} {
	return s.AdvancedSettings
}

func (s *RLJobSettings) GetBusinessUserId() *string {
	return s.BusinessUserId
}

func (s *RLJobSettings) GetCaller() *string {
	return s.Caller
}

func (s *RLJobSettings) GetEnableRDMA() *bool {
	return s.EnableRDMA
}

func (s *RLJobSettings) GetPipelineId() *string {
	return s.PipelineId
}

func (s *RLJobSettings) GetTags() map[string]*string {
	return s.Tags
}

func (s *RLJobSettings) SetAdvancedSettings(v map[string]interface{}) *RLJobSettings {
	s.AdvancedSettings = v
	return s
}

func (s *RLJobSettings) SetBusinessUserId(v string) *RLJobSettings {
	s.BusinessUserId = &v
	return s
}

func (s *RLJobSettings) SetCaller(v string) *RLJobSettings {
	s.Caller = &v
	return s
}

func (s *RLJobSettings) SetEnableRDMA(v bool) *RLJobSettings {
	s.EnableRDMA = &v
	return s
}

func (s *RLJobSettings) SetPipelineId(v string) *RLJobSettings {
	s.PipelineId = &v
	return s
}

func (s *RLJobSettings) SetTags(v map[string]*string) *RLJobSettings {
	s.Tags = v
	return s
}

func (s *RLJobSettings) Validate() error {
	return dara.Validate(s)
}

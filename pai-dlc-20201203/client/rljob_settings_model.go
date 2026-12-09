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
	// The key-value conventions for advanced settings inherited from DLC. Runtime values must be strings and keys cannot be empty. Whether specific options take effect depends on the support of the runtime environment.
	//
	// example:
	//
	// {"EnableDinD":"true"}
	AdvancedSettings map[string]interface{} `json:"AdvancedSettings,omitempty" xml:"AdvancedSettings,omitempty"`
	// The ID of the user associated with the job, which follows the trusted caller rules of DLC.
	//
	// example:
	//
	// 166924
	BusinessUserId *string `json:"BusinessUserId,omitempty" xml:"BusinessUserId,omitempty"`
	// The caller identifier, which is consistent with DLC Settings.Caller.
	//
	// example:
	//
	// pai-cli
	Caller *string `json:"Caller,omitempty" xml:"Caller,omitempty"`
	// The RDMA configuration inherited from DLC, where its effectiveness depends on the quota and runtime environment.
	//
	// example:
	//
	// true
	EnableRDMA *bool `json:"EnableRDMA,omitempty" xml:"EnableRDMA,omitempty"`
	// The workflow ID, which is consistent with DLC Settings.PipelineId.
	//
	// example:
	//
	// pid-123456
	PipelineId *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	// The DLC job tags, where the scenario uses rls.scene.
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

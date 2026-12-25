// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLJobObservabilityConfig interface {
	dara.Model
	String() string
	GoString() string
	SetRayDashboardEnabled(v bool) *RLJobObservabilityConfig
	GetRayDashboardEnabled() *bool
	SetXfuseEnabled(v bool) *RLJobObservabilityConfig
	GetXfuseEnabled() *bool
}

type RLJobObservabilityConfig struct {
	// 是否开启 Ray Dashboard 入口。Ray 后端缺省 true，Monarch 后端缺省 false；Monarch 不接受 true
	//
	// example:
	//
	// true
	RayDashboardEnabled *bool `json:"RayDashboardEnabled,omitempty" xml:"RayDashboardEnabled,omitempty"`
	// 是否启用训练观测数据采集，默认 true。
	//
	// example:
	//
	// true
	XfuseEnabled *bool `json:"XfuseEnabled,omitempty" xml:"XfuseEnabled,omitempty"`
}

func (s RLJobObservabilityConfig) String() string {
	return dara.Prettify(s)
}

func (s RLJobObservabilityConfig) GoString() string {
	return s.String()
}

func (s *RLJobObservabilityConfig) GetRayDashboardEnabled() *bool {
	return s.RayDashboardEnabled
}

func (s *RLJobObservabilityConfig) GetXfuseEnabled() *bool {
	return s.XfuseEnabled
}

func (s *RLJobObservabilityConfig) SetRayDashboardEnabled(v bool) *RLJobObservabilityConfig {
	s.RayDashboardEnabled = &v
	return s
}

func (s *RLJobObservabilityConfig) SetXfuseEnabled(v bool) *RLJobObservabilityConfig {
	s.XfuseEnabled = &v
	return s
}

func (s *RLJobObservabilityConfig) Validate() error {
	return dara.Validate(s)
}

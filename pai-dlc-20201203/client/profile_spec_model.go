// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iProfileSpec interface {
	dara.Model
	String() string
	GoString() string
	SetModules(v []*ProfileSpecModules) *ProfileSpec
	GetModules() []*ProfileSpecModules
	SetWindowSeconds(v int32) *ProfileSpec
	GetWindowSeconds() *int32
}

type ProfileSpec struct {
	// 采集模块。省略时使用 cpu-stack 和 gpu-kernel。模块名称区分大小写，同一请求中不能重复。未指定 gpu-kernel 时，CMS 补齐默认的 gpu-kernel 配置。
	Modules []*ProfileSpecModules `json:"Modules,omitempty" xml:"Modules,omitempty" type:"Repeated"`
	// Continuous 的采集窗口，单位为秒，范围为 5–300。省略时使用 30 秒。
	//
	// example:
	//
	// 30
	WindowSeconds *int32 `json:"WindowSeconds,omitempty" xml:"WindowSeconds,omitempty"`
}

func (s ProfileSpec) String() string {
	return dara.Prettify(s)
}

func (s ProfileSpec) GoString() string {
	return s.String()
}

func (s *ProfileSpec) GetModules() []*ProfileSpecModules {
	return s.Modules
}

func (s *ProfileSpec) GetWindowSeconds() *int32 {
	return s.WindowSeconds
}

func (s *ProfileSpec) SetModules(v []*ProfileSpecModules) *ProfileSpec {
	s.Modules = v
	return s
}

func (s *ProfileSpec) SetWindowSeconds(v int32) *ProfileSpec {
	s.WindowSeconds = &v
	return s
}

func (s *ProfileSpec) Validate() error {
	if s.Modules != nil {
		for _, item := range s.Modules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ProfileSpecModules struct {
	// 支持 gpucuda-metric、cpu-stack 和 gpu-kernel。GpuKernel 是 gpu-kernel 的别名。
	//
	// This parameter is required.
	//
	// example:
	//
	// gpu-kernel
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// gpu-kernel 支持配置模块参数。
	Params []*ProfileSpecModulesParams `json:"Params,omitempty" xml:"Params,omitempty" type:"Repeated"`
}

func (s ProfileSpecModules) String() string {
	return dara.Prettify(s)
}

func (s ProfileSpecModules) GoString() string {
	return s.String()
}

func (s *ProfileSpecModules) GetName() *string {
	return s.Name
}

func (s *ProfileSpecModules) GetParams() []*ProfileSpecModulesParams {
	return s.Params
}

func (s *ProfileSpecModules) SetName(v string) *ProfileSpecModules {
	s.Name = &v
	return s
}

func (s *ProfileSpecModules) SetParams(v []*ProfileSpecModulesParams) *ProfileSpecModules {
	s.Params = v
	return s
}

func (s *ProfileSpecModules) Validate() error {
	if s.Params != nil {
		for _, item := range s.Params {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ProfileSpecModulesParams struct {
	// 模块参数名称。同一模块内名称不能重复。
	//
	// This parameter is required.
	//
	// example:
	//
	// backend
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// 按参数名传字符串。backend 支持 NonCupti 和 CuptiCoolBPF，默认 NonCupti。cudaGraphEnabled 支持 true 和 false，默认 false，为 true 时须指定 CuptiCoolBPF。samplingFrequency 支持 1–1000 Hz 的整数，可带 Hz 后缀，默认 100。samplingProbability 支持 0–100 的整数，默认 10，仅 NonCupti 后端使用。
	//
	// This parameter is required.
	//
	// example:
	//
	// NonCupti
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ProfileSpecModulesParams) String() string {
	return dara.Prettify(s)
}

func (s ProfileSpecModulesParams) GoString() string {
	return s.String()
}

func (s *ProfileSpecModulesParams) GetKey() *string {
	return s.Key
}

func (s *ProfileSpecModulesParams) GetValue() *string {
	return s.Value
}

func (s *ProfileSpecModulesParams) SetKey(v string) *ProfileSpecModulesParams {
	s.Key = &v
	return s
}

func (s *ProfileSpecModulesParams) SetValue(v string) *ProfileSpecModulesParams {
	s.Value = &v
	return s
}

func (s *ProfileSpecModulesParams) Validate() error {
	return dara.Validate(s)
}

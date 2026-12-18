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
	// The collection modules. Default value: cpu-stack and gpu-kernel. Module names are case-sensitive and must be unique within the same request. If gpu-kernel is not specified, CMS adds the default gpu-kernel configuration.
	Modules []*ProfileSpecModules `json:"Modules,omitempty" xml:"Modules,omitempty" type:"Repeated"`
	// The continuous capture window, in seconds. Valid values: 5 to 300. Default value: 30.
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
	// The name of the collection module. Valid values: gpucuda-metric, cpu-stack, and gpu-kernel. GpuKernel is an alias for gpu-kernel.
	//
	// This parameter is required.
	//
	// example:
	//
	// gpu-kernel
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The parameters for the gpu-kernel module.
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
	// The name of the module parameter. Parameter names must be unique within the same module.
	//
	// This parameter is required.
	//
	// example:
	//
	// backend
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The value of the module parameter, specified as a string based on the parameter name. For backend, valid values are NonCupti and CuptiCoolBPF. Default value: NonCupti. For cudaGraphEnabled, valid values are true and false. Default value: false. If this parameter is set to true, you must specify CuptiCoolBPF for backend. For samplingFrequency, valid values are integers from 1 to 1000, and the Hz suffix is supported. Default value: 100. For samplingProbability, valid values are integers from 0 to 100. Default value: 10. This parameter is used only for the NonCupti backend.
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

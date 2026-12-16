// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPluginSupportKernelStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKernel(v string) *ListPluginSupportKernelStatusRequest
	GetKernel() *string
	SetOs(v string) *ListPluginSupportKernelStatusRequest
	GetOs() *string
}

type ListPluginSupportKernelStatusRequest struct {
	// The kernel version of the operating system.
	//
	// example:
	//
	// 4.18.0-553.34.1.el8_10.x86_64
	Kernel *string `json:"Kernel,omitempty" xml:"Kernel,omitempty"`
	// The operating system.
	//
	// example:
	//
	// rocky_linux
	Os *string `json:"Os,omitempty" xml:"Os,omitempty"`
}

func (s ListPluginSupportKernelStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPluginSupportKernelStatusRequest) GoString() string {
	return s.String()
}

func (s *ListPluginSupportKernelStatusRequest) GetKernel() *string {
	return s.Kernel
}

func (s *ListPluginSupportKernelStatusRequest) GetOs() *string {
	return s.Os
}

func (s *ListPluginSupportKernelStatusRequest) SetKernel(v string) *ListPluginSupportKernelStatusRequest {
	s.Kernel = &v
	return s
}

func (s *ListPluginSupportKernelStatusRequest) SetOs(v string) *ListPluginSupportKernelStatusRequest {
	s.Os = &v
	return s
}

func (s *ListPluginSupportKernelStatusRequest) Validate() error {
	return dara.Validate(s)
}

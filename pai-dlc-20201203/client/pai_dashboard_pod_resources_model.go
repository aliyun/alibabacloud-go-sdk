// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPaiDashboardPodResources interface {
	dara.Model
	String() string
	GoString() string
	SetCpu(v int32) *PaiDashboardPodResources
	GetCpu() *int32
	SetGpu(v int32) *PaiDashboardPodResources
	GetGpu() *int32
	SetMemoryGiB(v int32) *PaiDashboardPodResources
	GetMemoryGiB() *int32
}

type PaiDashboardPodResources struct {
	// The number of vCPUs for a Dashboard pod.
	//
	// example:
	//
	// 2
	Cpu *int32 `json:"Cpu,omitempty" xml:"Cpu,omitempty"`
	// The number of GPUs for a Dashboard pod. A value of 0 indicates that no GPU is requested.
	//
	// example:
	//
	// 0
	Gpu *int32 `json:"Gpu,omitempty" xml:"Gpu,omitempty"`
	// The memory in GiB for a Dashboard pod.
	//
	// example:
	//
	// 4
	MemoryGiB *int32 `json:"MemoryGiB,omitempty" xml:"MemoryGiB,omitempty"`
}

func (s PaiDashboardPodResources) String() string {
	return dara.Prettify(s)
}

func (s PaiDashboardPodResources) GoString() string {
	return s.String()
}

func (s *PaiDashboardPodResources) GetCpu() *int32 {
	return s.Cpu
}

func (s *PaiDashboardPodResources) GetGpu() *int32 {
	return s.Gpu
}

func (s *PaiDashboardPodResources) GetMemoryGiB() *int32 {
	return s.MemoryGiB
}

func (s *PaiDashboardPodResources) SetCpu(v int32) *PaiDashboardPodResources {
	s.Cpu = &v
	return s
}

func (s *PaiDashboardPodResources) SetGpu(v int32) *PaiDashboardPodResources {
	s.Gpu = &v
	return s
}

func (s *PaiDashboardPodResources) SetMemoryGiB(v int32) *PaiDashboardPodResources {
	s.MemoryGiB = &v
	return s
}

func (s *PaiDashboardPodResources) Validate() error {
	return dara.Validate(s)
}

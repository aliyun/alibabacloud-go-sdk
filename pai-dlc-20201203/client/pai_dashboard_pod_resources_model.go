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
	// Dashboard Pod 的 vCPU 数量
	//
	// example:
	//
	// 2
	Cpu *int32 `json:"Cpu,omitempty" xml:"Cpu,omitempty"`
	// Dashboard Pod 的 GPU 卡数，0 表示不申请 GPU
	//
	// example:
	//
	// 0
	Gpu *int32 `json:"Gpu,omitempty" xml:"Gpu,omitempty"`
	// Dashboard Pod 的内存（GiB）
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

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCostInstanceType interface {
	dara.Model
	String() string
	GoString() string
	SetCpu(v int32) *CostInstanceType
	GetCpu() *int32
	SetDataDisks(v []*DataDisk) *CostInstanceType
	GetDataDisks() []*DataDisk
	SetInstanceType(v string) *CostInstanceType
	GetInstanceType() *string
	SetMemory(v int32) *CostInstanceType
	GetMemory() *int32
	SetSystemDisk(v *SystemDisk) *CostInstanceType
	GetSystemDisk() *SystemDisk
}

type CostInstanceType struct {
	// The number of CPU cores.
	//
	// example:
	//
	// 16
	Cpu *int32 `json:"Cpu,omitempty" xml:"Cpu,omitempty"`
	// The list of data cloud disks.
	DataDisks []*DataDisk `json:"DataDisks,omitempty" xml:"DataDisks,omitempty" type:"Repeated"`
	// The list of instance types.
	//
	// example:
	//
	// ["ecs.g6.4xlarge"]
	InstanceType *string `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// The memory size.
	//
	// example:
	//
	// 64
	Memory *int32 `json:"Memory,omitempty" xml:"Memory,omitempty"`
	// The system cloud disk information.
	SystemDisk *SystemDisk `json:"SystemDisk,omitempty" xml:"SystemDisk,omitempty"`
}

func (s CostInstanceType) String() string {
	return dara.Prettify(s)
}

func (s CostInstanceType) GoString() string {
	return s.String()
}

func (s *CostInstanceType) GetCpu() *int32 {
	return s.Cpu
}

func (s *CostInstanceType) GetDataDisks() []*DataDisk {
	return s.DataDisks
}

func (s *CostInstanceType) GetInstanceType() *string {
	return s.InstanceType
}

func (s *CostInstanceType) GetMemory() *int32 {
	return s.Memory
}

func (s *CostInstanceType) GetSystemDisk() *SystemDisk {
	return s.SystemDisk
}

func (s *CostInstanceType) SetCpu(v int32) *CostInstanceType {
	s.Cpu = &v
	return s
}

func (s *CostInstanceType) SetDataDisks(v []*DataDisk) *CostInstanceType {
	s.DataDisks = v
	return s
}

func (s *CostInstanceType) SetInstanceType(v string) *CostInstanceType {
	s.InstanceType = &v
	return s
}

func (s *CostInstanceType) SetMemory(v int32) *CostInstanceType {
	s.Memory = &v
	return s
}

func (s *CostInstanceType) SetSystemDisk(v *SystemDisk) *CostInstanceType {
	s.SystemDisk = v
	return s
}

func (s *CostInstanceType) Validate() error {
	if s.DataDisks != nil {
		for _, item := range s.DataDisks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SystemDisk != nil {
		if err := s.SystemDisk.Validate(); err != nil {
			return err
		}
	}
	return nil
}

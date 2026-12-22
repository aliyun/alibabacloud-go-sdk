// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSystemDisk interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v string) *SystemDisk
	GetCategory() *string
	SetCount(v int32) *SystemDisk
	GetCount() *int32
	SetPerformanceLevel(v string) *SystemDisk
	GetPerformanceLevel() *string
	SetSize(v int32) *SystemDisk
	GetSize() *int32
}

type SystemDisk struct {
	// The disk category. Valid values:
	//
	// - cloud_efficiency: Ultra disk.
	//
	// - cloud_ssd: Standard SSD.
	//
	// - cloud_essd: ESSD.
	//
	// - cloud: Basic disk.
	//
	// This parameter is required.
	//
	// example:
	//
	// cloud_essd
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The number of system cloud disks per node. Default value: 1.
	//
	// example:
	//
	// 1
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The settings for the performance level (PL) when an ESSD is used as the system cloud disk. Valid values:
	//
	// - PL0: A single disk delivers up to 10,000 random read/write IOPS.
	//
	// - PL1 (default): A single disk delivers up to 50,000 random read/write IOPS.
	//
	// - PL2: A single disk delivers up to 100,000 random read/write IOPS.
	//
	// - PL3: A single disk delivers up to 1,000,000 random read/write IOPS.
	//
	// Default value: PL1.
	//
	// example:
	//
	// PL1
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// The size of the disk. Unit: GB.
	//
	// This parameter is required.
	//
	// example:
	//
	// 60
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s SystemDisk) String() string {
	return dara.Prettify(s)
}

func (s SystemDisk) GoString() string {
	return s.String()
}

func (s *SystemDisk) GetCategory() *string {
	return s.Category
}

func (s *SystemDisk) GetCount() *int32 {
	return s.Count
}

func (s *SystemDisk) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *SystemDisk) GetSize() *int32 {
	return s.Size
}

func (s *SystemDisk) SetCategory(v string) *SystemDisk {
	s.Category = &v
	return s
}

func (s *SystemDisk) SetCount(v int32) *SystemDisk {
	s.Count = &v
	return s
}

func (s *SystemDisk) SetPerformanceLevel(v string) *SystemDisk {
	s.PerformanceLevel = &v
	return s
}

func (s *SystemDisk) SetSize(v int32) *SystemDisk {
	s.Size = &v
	return s
}

func (s *SystemDisk) Validate() error {
	return dara.Validate(s)
}

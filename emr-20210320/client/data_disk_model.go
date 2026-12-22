// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDataDisk interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v string) *DataDisk
	GetCategory() *string
	SetCount(v int32) *DataDisk
	GetCount() *int32
	SetPerformanceLevel(v string) *DataDisk
	GetPerformanceLevel() *string
	SetSize(v int32) *DataDisk
	GetSize() *int32
}

type DataDisk struct {
	// The disk category. Valid values:
	//
	// - cloud_efficiency: ultra disk.
	//
	// - cloud_ssd: standard SSD.
	//
	// - cloud_essd: ESSD.
	//
	// - cloud: basic disk.
	//
	// This parameter is required.
	//
	// example:
	//
	// cloud_essd
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The number of disks.
	//
	// example:
	//
	// 5
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The Settings for the performance level (PL) of the ESSD when it is used as a data cloud disk. Unlike a standard SSD, an ESSD allows you to specify different performance levels. Valid values:
	//
	// - PL0: Up to 10,000 random read/write IOPS per disk.
	//
	// - PL1: Up to 50,000 random read/write IOPS per disk.
	//
	// - PL2: Up to 100,000 random read/write IOPS per disk.
	//
	// - PL3: Up to 1,000,000 random read/write IOPS per disk.
	//
	// Default value: PL1.
	//
	// example:
	//
	// PL1
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// The disk size, in GB.
	//
	// This parameter is required.
	//
	// example:
	//
	// 80
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s DataDisk) String() string {
	return dara.Prettify(s)
}

func (s DataDisk) GoString() string {
	return s.String()
}

func (s *DataDisk) GetCategory() *string {
	return s.Category
}

func (s *DataDisk) GetCount() *int32 {
	return s.Count
}

func (s *DataDisk) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *DataDisk) GetSize() *int32 {
	return s.Size
}

func (s *DataDisk) SetCategory(v string) *DataDisk {
	s.Category = &v
	return s
}

func (s *DataDisk) SetCount(v int32) *DataDisk {
	s.Count = &v
	return s
}

func (s *DataDisk) SetPerformanceLevel(v string) *DataDisk {
	s.PerformanceLevel = &v
	return s
}

func (s *DataDisk) SetSize(v int32) *DataDisk {
	s.Size = &v
	return s
}

func (s *DataDisk) Validate() error {
	return dara.Validate(s)
}

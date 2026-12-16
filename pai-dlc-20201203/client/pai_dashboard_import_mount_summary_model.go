// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPaiDashboardImportMountSummary interface {
	dara.Model
	String() string
	GoString() string
	SetCount(v int32) *PaiDashboardImportMountSummary
	GetCount() *int32
	SetStatus(v string) *PaiDashboardImportMountSummary
	GetStatus() *string
	SetTypes(v []*string) *PaiDashboardImportMountSummary
	GetTypes() []*string
}

type PaiDashboardImportMountSummary struct {
	// The number of read-only mounts.
	//
	// example:
	//
	// 2
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The publish status of the import configuration.
	//
	// example:
	//
	// Published
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The types of mounted datasets.
	//
	// example:
	//
	// ["nas"]
	Types []*string `json:"Types,omitempty" xml:"Types,omitempty" type:"Repeated"`
}

func (s PaiDashboardImportMountSummary) String() string {
	return dara.Prettify(s)
}

func (s PaiDashboardImportMountSummary) GoString() string {
	return s.String()
}

func (s *PaiDashboardImportMountSummary) GetCount() *int32 {
	return s.Count
}

func (s *PaiDashboardImportMountSummary) GetStatus() *string {
	return s.Status
}

func (s *PaiDashboardImportMountSummary) GetTypes() []*string {
	return s.Types
}

func (s *PaiDashboardImportMountSummary) SetCount(v int32) *PaiDashboardImportMountSummary {
	s.Count = &v
	return s
}

func (s *PaiDashboardImportMountSummary) SetStatus(v string) *PaiDashboardImportMountSummary {
	s.Status = &v
	return s
}

func (s *PaiDashboardImportMountSummary) SetTypes(v []*string) *PaiDashboardImportMountSummary {
	s.Types = v
	return s
}

func (s *PaiDashboardImportMountSummary) Validate() error {
	return dara.Validate(s)
}

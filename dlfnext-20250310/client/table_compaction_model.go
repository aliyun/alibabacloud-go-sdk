// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTableCompaction interface {
	dara.Model
	String() string
	GoString() string
	SetCatalogId(v string) *TableCompaction
	GetCatalogId() *string
	SetCuUsage(v float64) *TableCompaction
	GetCuUsage() *float64
	SetLastCompactedFileTime(v int64) *TableCompaction
	GetLastCompactedFileTime() *int64
	SetLatencyFileEarliestTime(v int64) *TableCompaction
	GetLatencyFileEarliestTime() *int64
	SetMaxLevel0FileCount(v string) *TableCompaction
	GetMaxLevel0FileCount() *string
	SetTableId(v string) *TableCompaction
	GetTableId() *string
}

type TableCompaction struct {
	// The data catalog ID.
	//
	// example:
	//
	// clg-paimon-xxx
	CatalogId *string `json:"catalogId,omitempty" xml:"catalogId,omitempty"`
	// The total CU usage.
	//
	// example:
	//
	// 1
	CuUsage *float64 `json:"cuUsage,omitempty" xml:"cuUsage,omitempty"`
	// Deprecated
	//
	// The time of the last compacted file.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 1759111660075
	LastCompactedFileTime *int64 `json:"lastCompactedFileTime,omitempty" xml:"lastCompactedFileTime,omitempty"`
	// The earliestCreationTime of the currently uncompacted files.
	//
	// example:
	//
	// 1760321763633
	LatencyFileEarliestTime *int64 `json:"latencyFileEarliestTime,omitempty" xml:"latencyFileEarliestTime,omitempty"`
	// Deprecated
	//
	// The number of Level0 files.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 1
	MaxLevel0FileCount *string `json:"maxLevel0FileCount,omitempty" xml:"maxLevel0FileCount,omitempty"`
	// The table ID.
	//
	// example:
	//
	// tbl-xxx
	TableId *string `json:"tableId,omitempty" xml:"tableId,omitempty"`
}

func (s TableCompaction) String() string {
	return dara.Prettify(s)
}

func (s TableCompaction) GoString() string {
	return s.String()
}

func (s *TableCompaction) GetCatalogId() *string {
	return s.CatalogId
}

func (s *TableCompaction) GetCuUsage() *float64 {
	return s.CuUsage
}

func (s *TableCompaction) GetLastCompactedFileTime() *int64 {
	return s.LastCompactedFileTime
}

func (s *TableCompaction) GetLatencyFileEarliestTime() *int64 {
	return s.LatencyFileEarliestTime
}

func (s *TableCompaction) GetMaxLevel0FileCount() *string {
	return s.MaxLevel0FileCount
}

func (s *TableCompaction) GetTableId() *string {
	return s.TableId
}

func (s *TableCompaction) SetCatalogId(v string) *TableCompaction {
	s.CatalogId = &v
	return s
}

func (s *TableCompaction) SetCuUsage(v float64) *TableCompaction {
	s.CuUsage = &v
	return s
}

func (s *TableCompaction) SetLastCompactedFileTime(v int64) *TableCompaction {
	s.LastCompactedFileTime = &v
	return s
}

func (s *TableCompaction) SetLatencyFileEarliestTime(v int64) *TableCompaction {
	s.LatencyFileEarliestTime = &v
	return s
}

func (s *TableCompaction) SetMaxLevel0FileCount(v string) *TableCompaction {
	s.MaxLevel0FileCount = &v
	return s
}

func (s *TableCompaction) SetTableId(v string) *TableCompaction {
	s.TableId = &v
	return s
}

func (s *TableCompaction) Validate() error {
	return dara.Validate(s)
}

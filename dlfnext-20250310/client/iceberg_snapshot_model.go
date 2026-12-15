// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIcebergSnapshot interface {
	dara.Model
	String() string
	GoString() string
	SetAddedRows(v int64) *IcebergSnapshot
	GetAddedRows() *int64
	SetId(v int64) *IcebergSnapshot
	GetId() *int64
	SetIdString(v string) *IcebergSnapshot
	GetIdString() *string
	SetOperation(v string) *IcebergSnapshot
	GetOperation() *string
	SetParentId(v int64) *IcebergSnapshot
	GetParentId() *int64
	SetParentIdString(v string) *IcebergSnapshot
	GetParentIdString() *string
	SetSchemaId(v int64) *IcebergSnapshot
	GetSchemaId() *int64
	SetSequenceNumber(v int64) *IcebergSnapshot
	GetSequenceNumber() *int64
	SetSummary(v map[string]*string) *IcebergSnapshot
	GetSummary() map[string]*string
	SetTimestampMillis(v int64) *IcebergSnapshot
	GetTimestampMillis() *int64
}

type IcebergSnapshot struct {
	// The number of added rows.
	//
	// example:
	//
	// 20
	AddedRows *int64 `json:"addedRows,omitempty" xml:"addedRows,omitempty"`
	// id
	//
	// example:
	//
	// 2443368274334000657
	Id *int64 `json:"id,omitempty" xml:"id,omitempty"`
	// The string representation of the snapshot ID.
	//
	// example:
	//
	// 2443368274334000657
	IdString *string `json:"idString,omitempty" xml:"idString,omitempty"`
	// The operation.
	//
	// example:
	//
	// append
	Operation *string `json:"operation,omitempty" xml:"operation,omitempty"`
	// The parent ID.
	//
	// example:
	//
	// 0
	ParentId *int64 `json:"parentId,omitempty" xml:"parentId,omitempty"`
	// The string representation of the parent snapshot ID.
	//
	// example:
	//
	// 0
	ParentIdString *string `json:"parentIdString,omitempty" xml:"parentIdString,omitempty"`
	// The schema ID.
	//
	// example:
	//
	// 0
	SchemaId *int64 `json:"schemaId,omitempty" xml:"schemaId,omitempty"`
	// The sequence number.
	//
	// example:
	//
	// 1
	SequenceNumber *int64 `json:"sequenceNumber,omitempty" xml:"sequenceNumber,omitempty"`
	// The summary.
	//
	// example:
	//
	// {"operation":"append","total-records":"3"}
	Summary map[string]*string `json:"summary,omitempty" xml:"summary,omitempty"`
	// The timestamp.
	//
	// example:
	//
	// 1750313724369
	TimestampMillis *int64 `json:"timestampMillis,omitempty" xml:"timestampMillis,omitempty"`
}

func (s IcebergSnapshot) String() string {
	return dara.Prettify(s)
}

func (s IcebergSnapshot) GoString() string {
	return s.String()
}

func (s *IcebergSnapshot) GetAddedRows() *int64 {
	return s.AddedRows
}

func (s *IcebergSnapshot) GetId() *int64 {
	return s.Id
}

func (s *IcebergSnapshot) GetIdString() *string {
	return s.IdString
}

func (s *IcebergSnapshot) GetOperation() *string {
	return s.Operation
}

func (s *IcebergSnapshot) GetParentId() *int64 {
	return s.ParentId
}

func (s *IcebergSnapshot) GetParentIdString() *string {
	return s.ParentIdString
}

func (s *IcebergSnapshot) GetSchemaId() *int64 {
	return s.SchemaId
}

func (s *IcebergSnapshot) GetSequenceNumber() *int64 {
	return s.SequenceNumber
}

func (s *IcebergSnapshot) GetSummary() map[string]*string {
	return s.Summary
}

func (s *IcebergSnapshot) GetTimestampMillis() *int64 {
	return s.TimestampMillis
}

func (s *IcebergSnapshot) SetAddedRows(v int64) *IcebergSnapshot {
	s.AddedRows = &v
	return s
}

func (s *IcebergSnapshot) SetId(v int64) *IcebergSnapshot {
	s.Id = &v
	return s
}

func (s *IcebergSnapshot) SetIdString(v string) *IcebergSnapshot {
	s.IdString = &v
	return s
}

func (s *IcebergSnapshot) SetOperation(v string) *IcebergSnapshot {
	s.Operation = &v
	return s
}

func (s *IcebergSnapshot) SetParentId(v int64) *IcebergSnapshot {
	s.ParentId = &v
	return s
}

func (s *IcebergSnapshot) SetParentIdString(v string) *IcebergSnapshot {
	s.ParentIdString = &v
	return s
}

func (s *IcebergSnapshot) SetSchemaId(v int64) *IcebergSnapshot {
	s.SchemaId = &v
	return s
}

func (s *IcebergSnapshot) SetSequenceNumber(v int64) *IcebergSnapshot {
	s.SequenceNumber = &v
	return s
}

func (s *IcebergSnapshot) SetSummary(v map[string]*string) *IcebergSnapshot {
	s.Summary = v
	return s
}

func (s *IcebergSnapshot) SetTimestampMillis(v int64) *IcebergSnapshot {
	s.TimestampMillis = &v
	return s
}

func (s *IcebergSnapshot) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAppDatabaseRecordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *DeleteAppDatabaseRecordRequest
	GetBizId() *string
	SetCheckReferences(v bool) *DeleteAppDatabaseRecordRequest
	GetCheckReferences() *bool
	SetExpectedRevision(v int64) *DeleteAppDatabaseRecordRequest
	GetExpectedRevision() *int64
	SetId(v string) *DeleteAppDatabaseRecordRequest
	GetId() *string
	SetTable(v string) *DeleteAppDatabaseRecordRequest
	GetTable() *string
}

type DeleteAppDatabaseRecordRequest struct {
	BizId            *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	CheckReferences  *bool   `json:"CheckReferences,omitempty" xml:"CheckReferences,omitempty"`
	ExpectedRevision *int64  `json:"ExpectedRevision,omitempty" xml:"ExpectedRevision,omitempty"`
	Id               *string `json:"Id,omitempty" xml:"Id,omitempty"`
	Table            *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s DeleteAppDatabaseRecordRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAppDatabaseRecordRequest) GoString() string {
	return s.String()
}

func (s *DeleteAppDatabaseRecordRequest) GetBizId() *string {
	return s.BizId
}

func (s *DeleteAppDatabaseRecordRequest) GetCheckReferences() *bool {
	return s.CheckReferences
}

func (s *DeleteAppDatabaseRecordRequest) GetExpectedRevision() *int64 {
	return s.ExpectedRevision
}

func (s *DeleteAppDatabaseRecordRequest) GetId() *string {
	return s.Id
}

func (s *DeleteAppDatabaseRecordRequest) GetTable() *string {
	return s.Table
}

func (s *DeleteAppDatabaseRecordRequest) SetBizId(v string) *DeleteAppDatabaseRecordRequest {
	s.BizId = &v
	return s
}

func (s *DeleteAppDatabaseRecordRequest) SetCheckReferences(v bool) *DeleteAppDatabaseRecordRequest {
	s.CheckReferences = &v
	return s
}

func (s *DeleteAppDatabaseRecordRequest) SetExpectedRevision(v int64) *DeleteAppDatabaseRecordRequest {
	s.ExpectedRevision = &v
	return s
}

func (s *DeleteAppDatabaseRecordRequest) SetId(v string) *DeleteAppDatabaseRecordRequest {
	s.Id = &v
	return s
}

func (s *DeleteAppDatabaseRecordRequest) SetTable(v string) *DeleteAppDatabaseRecordRequest {
	s.Table = &v
	return s
}

func (s *DeleteAppDatabaseRecordRequest) Validate() error {
	return dara.Validate(s)
}

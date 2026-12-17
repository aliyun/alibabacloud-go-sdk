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
	// The business ID of the target site. Use a site that the current account has permissions to manage and that has been initialized with the standard CMS.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// Specifies whether to check reference relationships. This parameter must be set to true when you delete categories or single pages.
	//
	// example:
	//
	// true
	CheckReferences *bool `json:"CheckReferences,omitempty" xml:"CheckReferences,omitempty"`
	// Required when modifying a record that has a version number. Use the revision returned when you read the record. If a version conflict occurs, re-read the record first.
	//
	// example:
	//
	// 2
	ExpectedRevision *int64 `json:"ExpectedRevision,omitempty" xml:"ExpectedRevision,omitempty"`
	// The UUID of the target record.
	//
	// example:
	//
	// c45ac3e8-e885-4b8f-91c9-b5b9a3103c21
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the site content table. Use lowercase table names. The valid values depend on the operation. For example, products represents commodities.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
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

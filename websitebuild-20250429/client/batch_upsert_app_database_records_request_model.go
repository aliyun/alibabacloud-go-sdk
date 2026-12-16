// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchUpsertAppDatabaseRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *BatchUpsertAppDatabaseRecordsRequest
	GetBizId() *string
	SetConflictKey(v string) *BatchUpsertAppDatabaseRecordsRequest
	GetConflictKey() *string
	SetLimit(v int32) *BatchUpsertAppDatabaseRecordsRequest
	GetLimit() *int32
	SetOnExisting(v string) *BatchUpsertAppDatabaseRecordsRequest
	GetOnExisting() *string
	SetRecords(v []map[string]interface{}) *BatchUpsertAppDatabaseRecordsRequest
	GetRecords() []map[string]interface{}
	SetTable(v string) *BatchUpsertAppDatabaseRecordsRequest
	GetTable() *string
}

type BatchUpsertAppDatabaseRecordsRequest struct {
	// The business ID of the target site. Specify a site that the current account has permissions to manage and for which the standard CMS is initialized.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The key used to determine whether a record already exists. Use external_sync_key for products, articles, cases, blogs, and media, type_slug for categories, and relation_edge for content associations.
	//
	// example:
	//
	// external_sync_key
	ConflictKey *string `json:"ConflictKey,omitempty" xml:"ConflictKey,omitempty"`
	// The maximum number of records to process in this request. The maximum value is 200.
	//
	// example:
	//
	// 50
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The action to take when an active record is matched. require_revision updates the record based on the version, and skip skips existing versioned records.
	//
	// example:
	//
	// require_revision
	OnExisting *string `json:"OnExisting,omitempty" xml:"OnExisting,omitempty"`
	// Each element represents a record and contains the fields that correspond to the conflict key. To update an existing versioned record that matches the conflict key, specify ExpectedRevision in the element.
	Records []map[string]interface{} `json:"Records,omitempty" xml:"Records,omitempty" type:"Repeated"`
	// The name of the site content table. Use lowercase letters for the table name. The valid values depend on the operation. For example, products refers to products.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s BatchUpsertAppDatabaseRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchUpsertAppDatabaseRecordsRequest) GoString() string {
	return s.String()
}

func (s *BatchUpsertAppDatabaseRecordsRequest) GetBizId() *string {
	return s.BizId
}

func (s *BatchUpsertAppDatabaseRecordsRequest) GetConflictKey() *string {
	return s.ConflictKey
}

func (s *BatchUpsertAppDatabaseRecordsRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *BatchUpsertAppDatabaseRecordsRequest) GetOnExisting() *string {
	return s.OnExisting
}

func (s *BatchUpsertAppDatabaseRecordsRequest) GetRecords() []map[string]interface{} {
	return s.Records
}

func (s *BatchUpsertAppDatabaseRecordsRequest) GetTable() *string {
	return s.Table
}

func (s *BatchUpsertAppDatabaseRecordsRequest) SetBizId(v string) *BatchUpsertAppDatabaseRecordsRequest {
	s.BizId = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsRequest) SetConflictKey(v string) *BatchUpsertAppDatabaseRecordsRequest {
	s.ConflictKey = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsRequest) SetLimit(v int32) *BatchUpsertAppDatabaseRecordsRequest {
	s.Limit = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsRequest) SetOnExisting(v string) *BatchUpsertAppDatabaseRecordsRequest {
	s.OnExisting = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsRequest) SetRecords(v []map[string]interface{}) *BatchUpsertAppDatabaseRecordsRequest {
	s.Records = v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsRequest) SetTable(v string) *BatchUpsertAppDatabaseRecordsRequest {
	s.Table = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsRequest) Validate() error {
	return dara.Validate(s)
}

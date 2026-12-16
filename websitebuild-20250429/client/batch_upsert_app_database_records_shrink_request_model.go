// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchUpsertAppDatabaseRecordsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *BatchUpsertAppDatabaseRecordsShrinkRequest
	GetBizId() *string
	SetConflictKey(v string) *BatchUpsertAppDatabaseRecordsShrinkRequest
	GetConflictKey() *string
	SetLimit(v int32) *BatchUpsertAppDatabaseRecordsShrinkRequest
	GetLimit() *int32
	SetOnExisting(v string) *BatchUpsertAppDatabaseRecordsShrinkRequest
	GetOnExisting() *string
	SetRecordsShrink(v string) *BatchUpsertAppDatabaseRecordsShrinkRequest
	GetRecordsShrink() *string
	SetTable(v string) *BatchUpsertAppDatabaseRecordsShrinkRequest
	GetTable() *string
}

type BatchUpsertAppDatabaseRecordsShrinkRequest struct {
	// The business ID of the target site. Use a site that the current account has permissions to manage and that has the standard CMS initialized.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The key used to determine whether a record already exists. Use external_sync_key for products, articles, cases, blogs, and media. Use type_slug for categories. Use relation_edge for content associations.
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
	// The processing method when a valid record is matched. require_revision updates the record by version, and skip skips existing versioned records.
	//
	// example:
	//
	// require_revision
	OnExisting *string `json:"OnExisting,omitempty" xml:"OnExisting,omitempty"`
	// Each element is a record that contains the fields corresponding to the conflict key. When an existing versioned record is matched and updated, provide ExpectedRevision in the element.
	RecordsShrink *string `json:"Records,omitempty" xml:"Records,omitempty"`
	// The name of the site content table. Use lowercase table names. The available options depend on the operation. For example, products represents items.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s BatchUpsertAppDatabaseRecordsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchUpsertAppDatabaseRecordsShrinkRequest) GoString() string {
	return s.String()
}

func (s *BatchUpsertAppDatabaseRecordsShrinkRequest) GetBizId() *string {
	return s.BizId
}

func (s *BatchUpsertAppDatabaseRecordsShrinkRequest) GetConflictKey() *string {
	return s.ConflictKey
}

func (s *BatchUpsertAppDatabaseRecordsShrinkRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *BatchUpsertAppDatabaseRecordsShrinkRequest) GetOnExisting() *string {
	return s.OnExisting
}

func (s *BatchUpsertAppDatabaseRecordsShrinkRequest) GetRecordsShrink() *string {
	return s.RecordsShrink
}

func (s *BatchUpsertAppDatabaseRecordsShrinkRequest) GetTable() *string {
	return s.Table
}

func (s *BatchUpsertAppDatabaseRecordsShrinkRequest) SetBizId(v string) *BatchUpsertAppDatabaseRecordsShrinkRequest {
	s.BizId = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsShrinkRequest) SetConflictKey(v string) *BatchUpsertAppDatabaseRecordsShrinkRequest {
	s.ConflictKey = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsShrinkRequest) SetLimit(v int32) *BatchUpsertAppDatabaseRecordsShrinkRequest {
	s.Limit = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsShrinkRequest) SetOnExisting(v string) *BatchUpsertAppDatabaseRecordsShrinkRequest {
	s.OnExisting = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsShrinkRequest) SetRecordsShrink(v string) *BatchUpsertAppDatabaseRecordsShrinkRequest {
	s.RecordsShrink = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsShrinkRequest) SetTable(v string) *BatchUpsertAppDatabaseRecordsShrinkRequest {
	s.Table = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsShrinkRequest) Validate() error {
	return dara.Validate(s)
}

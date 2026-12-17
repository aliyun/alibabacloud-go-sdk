// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchUpdateAppDatabaseRecordsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *BatchUpdateAppDatabaseRecordsShrinkRequest
	GetBizId() *string
	SetExpectedRevisionsShrink(v string) *BatchUpdateAppDatabaseRecordsShrinkRequest
	GetExpectedRevisionsShrink() *string
	SetFiltersShrink(v string) *BatchUpdateAppDatabaseRecordsShrinkRequest
	GetFiltersShrink() *string
	SetIdsShrink(v string) *BatchUpdateAppDatabaseRecordsShrinkRequest
	GetIdsShrink() *string
	SetLimit(v int32) *BatchUpdateAppDatabaseRecordsShrinkRequest
	GetLimit() *int32
	SetPatchShrink(v string) *BatchUpdateAppDatabaseRecordsShrinkRequest
	GetPatchShrink() *string
	SetTable(v string) *BatchUpdateAppDatabaseRecordsShrinkRequest
	GetTable() *string
}

type BatchUpdateAppDatabaseRecordsShrinkRequest struct {
	// The business ID of the target site. Specify a site that the current account has permissions to manage and that has standard CMS initialized.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The mapping from primary keys to expected versions.
	ExpectedRevisionsShrink *string `json:"ExpectedRevisions,omitempty" xml:"ExpectedRevisions,omitempty"`
	// The filter conditions in JSON format. This parameter is mutually exclusive with ids. All matched records are updated.
	FiltersShrink *string `json:"Filters,omitempty" xml:"Filters,omitempty"`
	// The primary keys of the records to update. This parameter is mutually exclusive with filters.
	IdsShrink *string `json:"Ids,omitempty" xml:"Ids,omitempty"`
	// The maximum number of records to process in this request. Maximum value: 200.
	//
	// example:
	//
	// 50
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The unified update payload in JSON format. The fields must be included in the write whitelist.
	PatchShrink *string `json:"Patch,omitempty" xml:"Patch,omitempty"`
	// The name of the site content table. Use lowercase letters for the table name. The valid values depend on the operation. For example, products indicates commodities.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s BatchUpdateAppDatabaseRecordsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchUpdateAppDatabaseRecordsShrinkRequest) GoString() string {
	return s.String()
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) GetBizId() *string {
	return s.BizId
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) GetExpectedRevisionsShrink() *string {
	return s.ExpectedRevisionsShrink
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) GetFiltersShrink() *string {
	return s.FiltersShrink
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) GetIdsShrink() *string {
	return s.IdsShrink
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) GetPatchShrink() *string {
	return s.PatchShrink
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) GetTable() *string {
	return s.Table
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) SetBizId(v string) *BatchUpdateAppDatabaseRecordsShrinkRequest {
	s.BizId = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) SetExpectedRevisionsShrink(v string) *BatchUpdateAppDatabaseRecordsShrinkRequest {
	s.ExpectedRevisionsShrink = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) SetFiltersShrink(v string) *BatchUpdateAppDatabaseRecordsShrinkRequest {
	s.FiltersShrink = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) SetIdsShrink(v string) *BatchUpdateAppDatabaseRecordsShrinkRequest {
	s.IdsShrink = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) SetLimit(v int32) *BatchUpdateAppDatabaseRecordsShrinkRequest {
	s.Limit = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) SetPatchShrink(v string) *BatchUpdateAppDatabaseRecordsShrinkRequest {
	s.PatchShrink = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) SetTable(v string) *BatchUpdateAppDatabaseRecordsShrinkRequest {
	s.Table = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsShrinkRequest) Validate() error {
	return dara.Validate(s)
}

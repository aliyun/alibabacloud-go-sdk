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
	// The business ID of the target site. Specify a site that the current account has permissions to manage and for which standard CMS is initialized.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The mapping of record UUIDs to expected version numbers. When updating versioned records by using Ids, you must provide a version for each record.
	//
	// example:
	//
	// {"c45ac3e8-e885-4b8f-91c9-b5b9a3103c21":2}
	ExpectedRevisionsShrink *string `json:"ExpectedRevisions,omitempty" xml:"ExpectedRevisions,omitempty"`
	// Used only to clear placeholder data. Only one condition is allowed: is_sample equals true. In this case, set is_deleted to true in Patch and omit Ids.
	FiltersShrink *string `json:"Filters,omitempty" xml:"Filters,omitempty"`
	// The UUIDs of the records to be updated. This parameter is mutually exclusive with Filters.
	IdsShrink *string `json:"Ids,omitempty" xml:"Ids,omitempty"`
	// The maximum number of records to process in this request. The maximum value is 200.
	//
	// example:
	//
	// 50
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// Contains only the writable columns to be modified. Fields not specified retain their original values.
	//
	// example:
	//
	// {"title":"Thickened recycled paper bag"}
	PatchShrink *string `json:"Patch,omitempty" xml:"Patch,omitempty"`
	// The name of the site content table in lowercase. The valid values depend on the operation. For example, products indicates commodities.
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

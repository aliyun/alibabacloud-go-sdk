// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchUpdateAppDatabaseRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *BatchUpdateAppDatabaseRecordsRequest
	GetBizId() *string
	SetExpectedRevisions(v map[string]*int64) *BatchUpdateAppDatabaseRecordsRequest
	GetExpectedRevisions() map[string]*int64
	SetFilters(v []map[string]interface{}) *BatchUpdateAppDatabaseRecordsRequest
	GetFilters() []map[string]interface{}
	SetIds(v []*string) *BatchUpdateAppDatabaseRecordsRequest
	GetIds() []*string
	SetLimit(v int32) *BatchUpdateAppDatabaseRecordsRequest
	GetLimit() *int32
	SetPatch(v map[string]interface{}) *BatchUpdateAppDatabaseRecordsRequest
	GetPatch() map[string]interface{}
	SetTable(v string) *BatchUpdateAppDatabaseRecordsRequest
	GetTable() *string
}

type BatchUpdateAppDatabaseRecordsRequest struct {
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
	ExpectedRevisions map[string]*int64 `json:"ExpectedRevisions,omitempty" xml:"ExpectedRevisions,omitempty"`
	// Used only to clear placeholder data. Only one condition is allowed: is_sample equals true. In this case, set is_deleted to true in Patch and omit Ids.
	Filters []map[string]interface{} `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	// The UUIDs of the records to be updated. This parameter is mutually exclusive with Filters.
	Ids []*string `json:"Ids,omitempty" xml:"Ids,omitempty" type:"Repeated"`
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
	Patch map[string]interface{} `json:"Patch,omitempty" xml:"Patch,omitempty"`
	// The name of the site content table in lowercase. The valid values depend on the operation. For example, products indicates commodities.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s BatchUpdateAppDatabaseRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchUpdateAppDatabaseRecordsRequest) GoString() string {
	return s.String()
}

func (s *BatchUpdateAppDatabaseRecordsRequest) GetBizId() *string {
	return s.BizId
}

func (s *BatchUpdateAppDatabaseRecordsRequest) GetExpectedRevisions() map[string]*int64 {
	return s.ExpectedRevisions
}

func (s *BatchUpdateAppDatabaseRecordsRequest) GetFilters() []map[string]interface{} {
	return s.Filters
}

func (s *BatchUpdateAppDatabaseRecordsRequest) GetIds() []*string {
	return s.Ids
}

func (s *BatchUpdateAppDatabaseRecordsRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *BatchUpdateAppDatabaseRecordsRequest) GetPatch() map[string]interface{} {
	return s.Patch
}

func (s *BatchUpdateAppDatabaseRecordsRequest) GetTable() *string {
	return s.Table
}

func (s *BatchUpdateAppDatabaseRecordsRequest) SetBizId(v string) *BatchUpdateAppDatabaseRecordsRequest {
	s.BizId = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsRequest) SetExpectedRevisions(v map[string]*int64) *BatchUpdateAppDatabaseRecordsRequest {
	s.ExpectedRevisions = v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsRequest) SetFilters(v []map[string]interface{}) *BatchUpdateAppDatabaseRecordsRequest {
	s.Filters = v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsRequest) SetIds(v []*string) *BatchUpdateAppDatabaseRecordsRequest {
	s.Ids = v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsRequest) SetLimit(v int32) *BatchUpdateAppDatabaseRecordsRequest {
	s.Limit = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsRequest) SetPatch(v map[string]interface{}) *BatchUpdateAppDatabaseRecordsRequest {
	s.Patch = v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsRequest) SetTable(v string) *BatchUpdateAppDatabaseRecordsRequest {
	s.Table = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsRequest) Validate() error {
	return dara.Validate(s)
}

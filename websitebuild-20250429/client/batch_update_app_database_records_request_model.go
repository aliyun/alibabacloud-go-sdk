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
	// The business ID of the target site. Specify a site that the current account has permissions to manage and that has standard CMS initialized.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The mapping from primary keys to expected versions.
	ExpectedRevisions map[string]*int64 `json:"ExpectedRevisions,omitempty" xml:"ExpectedRevisions,omitempty"`
	// The filter conditions in JSON format. This parameter is mutually exclusive with ids. All matched records are updated.
	Filters []map[string]interface{} `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	// The primary keys of the records to update. This parameter is mutually exclusive with filters.
	Ids []*string `json:"Ids,omitempty" xml:"Ids,omitempty" type:"Repeated"`
	// The maximum number of records to process in this request. Maximum value: 200.
	//
	// example:
	//
	// 50
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The unified update payload in JSON format. The fields must be included in the write whitelist.
	Patch map[string]interface{} `json:"Patch,omitempty" xml:"Patch,omitempty"`
	// The name of the site content table. Use lowercase letters for the table name. The valid values depend on the operation. For example, products indicates commodities.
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

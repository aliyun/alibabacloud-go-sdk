// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppDatabaseRecordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *GetAppDatabaseRecordRequest
	GetBizId() *string
	SetId(v string) *GetAppDatabaseRecordRequest
	GetId() *string
	SetInclude(v []*string) *GetAppDatabaseRecordRequest
	GetInclude() []*string
	SetIncludeDeleted(v bool) *GetAppDatabaseRecordRequest
	GetIncludeDeleted() *bool
	SetIncludeDeletedChildren(v bool) *GetAppDatabaseRecordRequest
	GetIncludeDeletedChildren() *bool
	SetLookupKey(v map[string]interface{}) *GetAppDatabaseRecordRequest
	GetLookupKey() map[string]interface{}
	SetTable(v string) *GetAppDatabaseRecordRequest
	GetTable() *string
}

type GetAppDatabaseRecordRequest struct {
	// The business ID of the target site. Use a site that the current account has permissions to manage and that has been initialized with the standard CMS.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The UUID of the record. If you specify Id, you cannot specify LookupKey at the same time.
	//
	// example:
	//
	// c45ac3e8-e885-4b8f-91c9-b5b9a3103c21
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The associated data to return at the same time. For products, you can expand product_skus and product_category_links.
	Include []*string `json:"Include,omitempty" xml:"Include,omitempty" type:"Repeated"`
	// Specifies whether to include soft-deleted primary records. Default value: false.
	//
	// example:
	//
	// false
	IncludeDeleted *bool `json:"IncludeDeleted,omitempty" xml:"IncludeDeleted,omitempty"`
	// Specifies whether to include soft-deleted child records when expanding associated data. Default value: false.
	//
	// example:
	//
	// false
	IncludeDeletedChildren *bool `json:"IncludeDeletedChildren,omitempty" xml:"IncludeDeletedChildren,omitempty"`
	// Looks up a record by business key. You can query products by Slug or ExternalSyncKey. For categories, you must specify both CategoryType and Slug. You cannot specify this parameter and Id at the same time.
	//
	// example:
	//
	// {"Slug":"paper-bag"}
	LookupKey map[string]interface{} `json:"LookupKey,omitempty" xml:"LookupKey,omitempty"`
	// The name of the site content table. Use lowercase table names. The valid values depend on the operation. For example, products represents products.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s GetAppDatabaseRecordRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAppDatabaseRecordRequest) GoString() string {
	return s.String()
}

func (s *GetAppDatabaseRecordRequest) GetBizId() *string {
	return s.BizId
}

func (s *GetAppDatabaseRecordRequest) GetId() *string {
	return s.Id
}

func (s *GetAppDatabaseRecordRequest) GetInclude() []*string {
	return s.Include
}

func (s *GetAppDatabaseRecordRequest) GetIncludeDeleted() *bool {
	return s.IncludeDeleted
}

func (s *GetAppDatabaseRecordRequest) GetIncludeDeletedChildren() *bool {
	return s.IncludeDeletedChildren
}

func (s *GetAppDatabaseRecordRequest) GetLookupKey() map[string]interface{} {
	return s.LookupKey
}

func (s *GetAppDatabaseRecordRequest) GetTable() *string {
	return s.Table
}

func (s *GetAppDatabaseRecordRequest) SetBizId(v string) *GetAppDatabaseRecordRequest {
	s.BizId = &v
	return s
}

func (s *GetAppDatabaseRecordRequest) SetId(v string) *GetAppDatabaseRecordRequest {
	s.Id = &v
	return s
}

func (s *GetAppDatabaseRecordRequest) SetInclude(v []*string) *GetAppDatabaseRecordRequest {
	s.Include = v
	return s
}

func (s *GetAppDatabaseRecordRequest) SetIncludeDeleted(v bool) *GetAppDatabaseRecordRequest {
	s.IncludeDeleted = &v
	return s
}

func (s *GetAppDatabaseRecordRequest) SetIncludeDeletedChildren(v bool) *GetAppDatabaseRecordRequest {
	s.IncludeDeletedChildren = &v
	return s
}

func (s *GetAppDatabaseRecordRequest) SetLookupKey(v map[string]interface{}) *GetAppDatabaseRecordRequest {
	s.LookupKey = v
	return s
}

func (s *GetAppDatabaseRecordRequest) SetTable(v string) *GetAppDatabaseRecordRequest {
	s.Table = &v
	return s
}

func (s *GetAppDatabaseRecordRequest) Validate() error {
	return dara.Validate(s)
}

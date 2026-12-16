// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppDatabaseRecordShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *GetAppDatabaseRecordShrinkRequest
	GetBizId() *string
	SetId(v string) *GetAppDatabaseRecordShrinkRequest
	GetId() *string
	SetIncludeShrink(v string) *GetAppDatabaseRecordShrinkRequest
	GetIncludeShrink() *string
	SetIncludeDeleted(v bool) *GetAppDatabaseRecordShrinkRequest
	GetIncludeDeleted() *bool
	SetIncludeDeletedChildren(v bool) *GetAppDatabaseRecordShrinkRequest
	GetIncludeDeletedChildren() *bool
	SetLookupKeyShrink(v string) *GetAppDatabaseRecordShrinkRequest
	GetLookupKeyShrink() *string
	SetTable(v string) *GetAppDatabaseRecordShrinkRequest
	GetTable() *string
}

type GetAppDatabaseRecordShrinkRequest struct {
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
	IncludeShrink *string `json:"Include,omitempty" xml:"Include,omitempty"`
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
	LookupKeyShrink *string `json:"LookupKey,omitempty" xml:"LookupKey,omitempty"`
	// The name of the site content table. Use lowercase table names. The valid values depend on the operation. For example, products represents products.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s GetAppDatabaseRecordShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAppDatabaseRecordShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetAppDatabaseRecordShrinkRequest) GetBizId() *string {
	return s.BizId
}

func (s *GetAppDatabaseRecordShrinkRequest) GetId() *string {
	return s.Id
}

func (s *GetAppDatabaseRecordShrinkRequest) GetIncludeShrink() *string {
	return s.IncludeShrink
}

func (s *GetAppDatabaseRecordShrinkRequest) GetIncludeDeleted() *bool {
	return s.IncludeDeleted
}

func (s *GetAppDatabaseRecordShrinkRequest) GetIncludeDeletedChildren() *bool {
	return s.IncludeDeletedChildren
}

func (s *GetAppDatabaseRecordShrinkRequest) GetLookupKeyShrink() *string {
	return s.LookupKeyShrink
}

func (s *GetAppDatabaseRecordShrinkRequest) GetTable() *string {
	return s.Table
}

func (s *GetAppDatabaseRecordShrinkRequest) SetBizId(v string) *GetAppDatabaseRecordShrinkRequest {
	s.BizId = &v
	return s
}

func (s *GetAppDatabaseRecordShrinkRequest) SetId(v string) *GetAppDatabaseRecordShrinkRequest {
	s.Id = &v
	return s
}

func (s *GetAppDatabaseRecordShrinkRequest) SetIncludeShrink(v string) *GetAppDatabaseRecordShrinkRequest {
	s.IncludeShrink = &v
	return s
}

func (s *GetAppDatabaseRecordShrinkRequest) SetIncludeDeleted(v bool) *GetAppDatabaseRecordShrinkRequest {
	s.IncludeDeleted = &v
	return s
}

func (s *GetAppDatabaseRecordShrinkRequest) SetIncludeDeletedChildren(v bool) *GetAppDatabaseRecordShrinkRequest {
	s.IncludeDeletedChildren = &v
	return s
}

func (s *GetAppDatabaseRecordShrinkRequest) SetLookupKeyShrink(v string) *GetAppDatabaseRecordShrinkRequest {
	s.LookupKeyShrink = &v
	return s
}

func (s *GetAppDatabaseRecordShrinkRequest) SetTable(v string) *GetAppDatabaseRecordShrinkRequest {
	s.Table = &v
	return s
}

func (s *GetAppDatabaseRecordShrinkRequest) Validate() error {
	return dara.Validate(s)
}

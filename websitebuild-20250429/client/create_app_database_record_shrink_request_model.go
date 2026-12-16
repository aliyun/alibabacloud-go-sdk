// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAppDatabaseRecordShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *CreateAppDatabaseRecordShrinkRequest
	GetBizId() *string
	SetClientToken(v string) *CreateAppDatabaseRecordShrinkRequest
	GetClientToken() *string
	SetRecordShrink(v string) *CreateAppDatabaseRecordShrinkRequest
	GetRecordShrink() *string
	SetTable(v string) *CreateAppDatabaseRecordShrinkRequest
	GetTable() *string
}

type CreateAppDatabaseRecordShrinkRequest struct {
	// The business ID of the target site. Use a site that is managed by the current account and initialized with the standard CMS.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The idempotency token used to identify a specific creation request. Keep the token and request content unchanged when you retry the request.
	//
	// example:
	//
	// catalog-001-create-01
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The record to be created. The keys are writable column names, and the values must match the data types of the columns. To add a product, you must provide the title and slug.
	//
	// example:
	//
	// {"title":"Recycled paper bag","slug":"paper-bag","status":"draft"}
	RecordShrink *string `json:"Record,omitempty" xml:"Record,omitempty"`
	// The name of the site content table. Use lowercase table names. The valid values depend on the operation. For example, products represents product data.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s CreateAppDatabaseRecordShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAppDatabaseRecordShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateAppDatabaseRecordShrinkRequest) GetBizId() *string {
	return s.BizId
}

func (s *CreateAppDatabaseRecordShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateAppDatabaseRecordShrinkRequest) GetRecordShrink() *string {
	return s.RecordShrink
}

func (s *CreateAppDatabaseRecordShrinkRequest) GetTable() *string {
	return s.Table
}

func (s *CreateAppDatabaseRecordShrinkRequest) SetBizId(v string) *CreateAppDatabaseRecordShrinkRequest {
	s.BizId = &v
	return s
}

func (s *CreateAppDatabaseRecordShrinkRequest) SetClientToken(v string) *CreateAppDatabaseRecordShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateAppDatabaseRecordShrinkRequest) SetRecordShrink(v string) *CreateAppDatabaseRecordShrinkRequest {
	s.RecordShrink = &v
	return s
}

func (s *CreateAppDatabaseRecordShrinkRequest) SetTable(v string) *CreateAppDatabaseRecordShrinkRequest {
	s.Table = &v
	return s
}

func (s *CreateAppDatabaseRecordShrinkRequest) Validate() error {
	return dara.Validate(s)
}

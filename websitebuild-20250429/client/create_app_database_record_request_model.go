// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAppDatabaseRecordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *CreateAppDatabaseRecordRequest
	GetBizId() *string
	SetClientToken(v string) *CreateAppDatabaseRecordRequest
	GetClientToken() *string
	SetRecord(v map[string]interface{}) *CreateAppDatabaseRecordRequest
	GetRecord() map[string]interface{}
	SetTable(v string) *CreateAppDatabaseRecordRequest
	GetTable() *string
}

type CreateAppDatabaseRecordRequest struct {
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
	Record map[string]interface{} `json:"Record,omitempty" xml:"Record,omitempty"`
	// The name of the site content table. Use lowercase table names. The valid values depend on the operation. For example, products represents product data.
	//
	// example:
	//
	// products
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s CreateAppDatabaseRecordRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAppDatabaseRecordRequest) GoString() string {
	return s.String()
}

func (s *CreateAppDatabaseRecordRequest) GetBizId() *string {
	return s.BizId
}

func (s *CreateAppDatabaseRecordRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateAppDatabaseRecordRequest) GetRecord() map[string]interface{} {
	return s.Record
}

func (s *CreateAppDatabaseRecordRequest) GetTable() *string {
	return s.Table
}

func (s *CreateAppDatabaseRecordRequest) SetBizId(v string) *CreateAppDatabaseRecordRequest {
	s.BizId = &v
	return s
}

func (s *CreateAppDatabaseRecordRequest) SetClientToken(v string) *CreateAppDatabaseRecordRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateAppDatabaseRecordRequest) SetRecord(v map[string]interface{}) *CreateAppDatabaseRecordRequest {
	s.Record = v
	return s
}

func (s *CreateAppDatabaseRecordRequest) SetTable(v string) *CreateAppDatabaseRecordRequest {
	s.Table = &v
	return s
}

func (s *CreateAppDatabaseRecordRequest) Validate() error {
	return dara.Validate(s)
}

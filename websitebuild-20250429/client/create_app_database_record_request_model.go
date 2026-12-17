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
	// The business ID of the target site. Use a site that the current account has permission to manage and that has standard CMS initialized.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The idempotency token used to identify the same creation request. Keep the token and request content unchanged when you retry the request.
	//
	// example:
	//
	// catalog-001-create-01
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The record in JSON format. The fields must be included in the write whitelist.
	Record map[string]interface{} `json:"Record,omitempty" xml:"Record,omitempty"`
	// The name of the site content table. Use lowercase table names. The available options depend on the operation. For example, products refers to the products table.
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

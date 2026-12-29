// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTableColumnsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCatalog(v string) *GetTableColumnsRequest
	GetCatalog() *string
	SetIncludeStandards(v bool) *GetTableColumnsRequest
	GetIncludeStandards() *bool
	SetOpTenantId(v int64) *GetTableColumnsRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetTableColumnsRequest
	GetOpUserId() *string
	SetTableGuid(v string) *GetTableColumnsRequest
	GetTableGuid() *string
	SetTableName(v string) *GetTableColumnsRequest
	GetTableName() *string
}

type GetTableColumnsRequest struct {
	// The catalog of the asset table, which is the name of the business unit or project.
	//
	// example:
	//
	// LD_test01_dev
	Catalog *string `json:"Catalog,omitempty" xml:"Catalog,omitempty"`
	// Specifies whether to return the standards associated with the fields. Default value: false. Standards are queried only when this parameter is set to true.
	//
	// example:
	//
	// false
	IncludeStandards *bool `json:"IncludeStandards,omitempty" xml:"IncludeStandards,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The GUID of the table. If this parameter is specified, it takes precedence, and the Catalog and TableName parameters are ignored even if they are specified.
	//
	// example:
	//
	// dp_ds_table_xxx
	TableGuid *string `json:"TableGuid,omitempty" xml:"TableGuid,omitempty"`
	// The table name.
	//
	// example:
	//
	// t_test01
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
}

func (s GetTableColumnsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTableColumnsRequest) GoString() string {
	return s.String()
}

func (s *GetTableColumnsRequest) GetCatalog() *string {
	return s.Catalog
}

func (s *GetTableColumnsRequest) GetIncludeStandards() *bool {
	return s.IncludeStandards
}

func (s *GetTableColumnsRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetTableColumnsRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetTableColumnsRequest) GetTableGuid() *string {
	return s.TableGuid
}

func (s *GetTableColumnsRequest) GetTableName() *string {
	return s.TableName
}

func (s *GetTableColumnsRequest) SetCatalog(v string) *GetTableColumnsRequest {
	s.Catalog = &v
	return s
}

func (s *GetTableColumnsRequest) SetIncludeStandards(v bool) *GetTableColumnsRequest {
	s.IncludeStandards = &v
	return s
}

func (s *GetTableColumnsRequest) SetOpTenantId(v int64) *GetTableColumnsRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetTableColumnsRequest) SetOpUserId(v string) *GetTableColumnsRequest {
	s.OpUserId = &v
	return s
}

func (s *GetTableColumnsRequest) SetTableGuid(v string) *GetTableColumnsRequest {
	s.TableGuid = &v
	return s
}

func (s *GetTableColumnsRequest) SetTableName(v string) *GetTableColumnsRequest {
	s.TableName = &v
	return s
}

func (s *GetTableColumnsRequest) Validate() error {
	return dara.Validate(s)
}

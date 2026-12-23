// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomOutputDestination interface {
	dara.Model
	String() string
	GoString() string
	SetCatalogId(v string) *CleanRoomOutputDestination
	GetCatalogId() *string
	SetCatalogName(v string) *CleanRoomOutputDestination
	GetCatalogName() *string
	SetDatabaseId(v string) *CleanRoomOutputDestination
	GetDatabaseId() *string
	SetDatabaseName(v string) *CleanRoomOutputDestination
	GetDatabaseName() *string
	SetDestinationType(v string) *CleanRoomOutputDestination
	GetDestinationType() *string
	SetTableFormat(v string) *CleanRoomOutputDestination
	GetTableFormat() *string
}

type CleanRoomOutputDestination struct {
	// 创建者账号下托管 Paimon catalog 的 ID。
	//
	// example:
	//
	// clg-paimon-0123456789abcdef0123456789abcdef
	CatalogId *string `json:"catalogId,omitempty" xml:"catalogId,omitempty"`
	// 创建者账号下目标 Paimon catalog 的名称。
	//
	// example:
	//
	// prod_paimon_catalog
	CatalogName *string `json:"catalogName,omitempty" xml:"catalogName,omitempty"`
	// 目标 Paimon 数据库的 databaseId。
	//
	// example:
	//
	// db-0123456789abcdef0123456789abcdef
	DatabaseId *string `json:"databaseId,omitempty" xml:"databaseId,omitempty"`
	// 目标 Paimon 数据库名称（位于创建者账号内且非 system 库）。
	//
	// example:
	//
	// cleanroom_outputs
	DatabaseName *string `json:"databaseName,omitempty" xml:"databaseName,omitempty"`
	// 输出目标类型，当前取值：TABLE。
	//
	// example:
	//
	// TABLE
	DestinationType *string `json:"destinationType,omitempty" xml:"destinationType,omitempty"`
	// 结果表格式，当前固定为 PAIMON。
	//
	// example:
	//
	// PAIMON
	TableFormat *string `json:"tableFormat,omitempty" xml:"tableFormat,omitempty"`
}

func (s CleanRoomOutputDestination) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomOutputDestination) GoString() string {
	return s.String()
}

func (s *CleanRoomOutputDestination) GetCatalogId() *string {
	return s.CatalogId
}

func (s *CleanRoomOutputDestination) GetCatalogName() *string {
	return s.CatalogName
}

func (s *CleanRoomOutputDestination) GetDatabaseId() *string {
	return s.DatabaseId
}

func (s *CleanRoomOutputDestination) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *CleanRoomOutputDestination) GetDestinationType() *string {
	return s.DestinationType
}

func (s *CleanRoomOutputDestination) GetTableFormat() *string {
	return s.TableFormat
}

func (s *CleanRoomOutputDestination) SetCatalogId(v string) *CleanRoomOutputDestination {
	s.CatalogId = &v
	return s
}

func (s *CleanRoomOutputDestination) SetCatalogName(v string) *CleanRoomOutputDestination {
	s.CatalogName = &v
	return s
}

func (s *CleanRoomOutputDestination) SetDatabaseId(v string) *CleanRoomOutputDestination {
	s.DatabaseId = &v
	return s
}

func (s *CleanRoomOutputDestination) SetDatabaseName(v string) *CleanRoomOutputDestination {
	s.DatabaseName = &v
	return s
}

func (s *CleanRoomOutputDestination) SetDestinationType(v string) *CleanRoomOutputDestination {
	s.DestinationType = &v
	return s
}

func (s *CleanRoomOutputDestination) SetTableFormat(v string) *CleanRoomOutputDestination {
	s.TableFormat = &v
	return s
}

func (s *CleanRoomOutputDestination) Validate() error {
	return dara.Validate(s)
}

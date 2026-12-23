// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomOutputDelivery interface {
	dara.Model
	String() string
	GoString() string
	SetCatalogId(v string) *CleanRoomOutputDelivery
	GetCatalogId() *string
	SetDatabaseName(v string) *CleanRoomOutputDelivery
	GetDatabaseName() *string
	SetDestinationType(v string) *CleanRoomOutputDelivery
	GetDestinationType() *string
	SetTableFormat(v string) *CleanRoomOutputDelivery
	GetTableFormat() *string
	SetTableId(v string) *CleanRoomOutputDelivery
	GetTableId() *string
	SetTableName(v string) *CleanRoomOutputDelivery
	GetTableName() *string
}

type CleanRoomOutputDelivery struct {
	// 结果表所在的创建者 DLF Paimon catalog ID。
	//
	// example:
	//
	// clg-paimon-0123456789abcdef0123456789abcdef
	CatalogId *string `json:"catalogId,omitempty" xml:"catalogId,omitempty"`
	// 结果表所在的数据库名称。
	//
	// example:
	//
	// cleanroom_outputs
	DatabaseName *string `json:"databaseName,omitempty" xml:"databaseName,omitempty"`
	// 结果交付目标类型，当前取值：TABLE。
	//
	// example:
	//
	// TABLE
	DestinationType *string `json:"destinationType,omitempty" xml:"destinationType,omitempty"`
	// 交付结果表的表格式，当前固定为 PAIMON。
	//
	// example:
	//
	// PAIMON
	TableFormat *string `json:"tableFormat,omitempty" xml:"tableFormat,omitempty"`
	// DLF 中已发布结果表的 tableId。
	//
	// example:
	//
	// tbl-0123456789abcdef0123456789abcdef
	TableId *string `json:"tableId,omitempty" xml:"tableId,omitempty"`
	// 实际创建的结果表名称（由逻辑输出表名附加本次运行 ID 后缀生成）。
	//
	// example:
	//
	// overlap_summary_crr_123e4567e89b12d3a456426614174000
	TableName *string `json:"tableName,omitempty" xml:"tableName,omitempty"`
}

func (s CleanRoomOutputDelivery) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomOutputDelivery) GoString() string {
	return s.String()
}

func (s *CleanRoomOutputDelivery) GetCatalogId() *string {
	return s.CatalogId
}

func (s *CleanRoomOutputDelivery) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *CleanRoomOutputDelivery) GetDestinationType() *string {
	return s.DestinationType
}

func (s *CleanRoomOutputDelivery) GetTableFormat() *string {
	return s.TableFormat
}

func (s *CleanRoomOutputDelivery) GetTableId() *string {
	return s.TableId
}

func (s *CleanRoomOutputDelivery) GetTableName() *string {
	return s.TableName
}

func (s *CleanRoomOutputDelivery) SetCatalogId(v string) *CleanRoomOutputDelivery {
	s.CatalogId = &v
	return s
}

func (s *CleanRoomOutputDelivery) SetDatabaseName(v string) *CleanRoomOutputDelivery {
	s.DatabaseName = &v
	return s
}

func (s *CleanRoomOutputDelivery) SetDestinationType(v string) *CleanRoomOutputDelivery {
	s.DestinationType = &v
	return s
}

func (s *CleanRoomOutputDelivery) SetTableFormat(v string) *CleanRoomOutputDelivery {
	s.TableFormat = &v
	return s
}

func (s *CleanRoomOutputDelivery) SetTableId(v string) *CleanRoomOutputDelivery {
	s.TableId = &v
	return s
}

func (s *CleanRoomOutputDelivery) SetTableName(v string) *CleanRoomOutputDelivery {
	s.TableName = &v
	return s
}

func (s *CleanRoomOutputDelivery) Validate() error {
	return dara.Validate(s)
}

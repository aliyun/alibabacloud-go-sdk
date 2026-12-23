// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomOutputDestinationSpec interface {
	dara.Model
	String() string
	GoString() string
	SetCatalogId(v string) *CleanRoomOutputDestinationSpec
	GetCatalogId() *string
	SetDatabaseName(v string) *CleanRoomOutputDestinationSpec
	GetDatabaseName() *string
	SetDestinationType(v string) *CleanRoomOutputDestinationSpec
	GetDestinationType() *string
	SetTableFormat(v string) *CleanRoomOutputDestinationSpec
	GetTableFormat() *string
}

type CleanRoomOutputDestinationSpec struct {
	// 创建者账号下的非共享托管 Paimon catalog ID（最长 64 个字符；destinationType 为 TABLE 时必填）。
	//
	// example:
	//
	// clg-paimon-0123456789abcdef0123456789abcdef
	CatalogId *string `json:"catalogId,omitempty" xml:"catalogId,omitempty"`
	// 目标 Paimon catalog 中已存在的非 system 数据库名称（最长 128 个字符；destinationType 为 TABLE 时必填）。
	//
	// example:
	//
	// cleanroom_outputs
	DatabaseName *string `json:"databaseName,omitempty" xml:"databaseName,omitempty"`
	// 输出目标类型，当前仅支持 TABLE。
	//
	// This parameter is required.
	//
	// example:
	//
	// TABLE
	DestinationType *string `json:"destinationType,omitempty" xml:"destinationType,omitempty"`
	// 目标表格式（可选），仅支持 PAIMON，省略时默认为 PAIMON。
	//
	// example:
	//
	// PAIMON
	TableFormat *string `json:"tableFormat,omitempty" xml:"tableFormat,omitempty"`
}

func (s CleanRoomOutputDestinationSpec) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomOutputDestinationSpec) GoString() string {
	return s.String()
}

func (s *CleanRoomOutputDestinationSpec) GetCatalogId() *string {
	return s.CatalogId
}

func (s *CleanRoomOutputDestinationSpec) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *CleanRoomOutputDestinationSpec) GetDestinationType() *string {
	return s.DestinationType
}

func (s *CleanRoomOutputDestinationSpec) GetTableFormat() *string {
	return s.TableFormat
}

func (s *CleanRoomOutputDestinationSpec) SetCatalogId(v string) *CleanRoomOutputDestinationSpec {
	s.CatalogId = &v
	return s
}

func (s *CleanRoomOutputDestinationSpec) SetDatabaseName(v string) *CleanRoomOutputDestinationSpec {
	s.DatabaseName = &v
	return s
}

func (s *CleanRoomOutputDestinationSpec) SetDestinationType(v string) *CleanRoomOutputDestinationSpec {
	s.DestinationType = &v
	return s
}

func (s *CleanRoomOutputDestinationSpec) SetTableFormat(v string) *CleanRoomOutputDestinationSpec {
	s.TableFormat = &v
	return s
}

func (s *CleanRoomOutputDestinationSpec) Validate() error {
	return dara.Validate(s)
}

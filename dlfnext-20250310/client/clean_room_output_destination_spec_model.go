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
	// The ID of the non-shared managed Paimon catalog under the creator account. The ID can be up to 64 characters in length. This parameter is required when destinationType is set to TABLE.
	//
	// example:
	//
	// clg-paimon-0123456789abcdef0123456789abcdef
	CatalogId *string `json:"catalogId,omitempty" xml:"catalogId,omitempty"`
	// The name of the existing non-system database in the destination Paimon catalog. The name can be up to 128 characters in length. This parameter is required when destinationType is set to TABLE.
	//
	// example:
	//
	// cleanroom_outputs
	DatabaseName *string `json:"databaseName,omitempty" xml:"databaseName,omitempty"`
	// The output destination type. Currently, only TABLE is supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// TABLE
	DestinationType *string `json:"destinationType,omitempty" xml:"destinationType,omitempty"`
	// The destination table format. Only PAIMON is supported. Default value: PAIMON.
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

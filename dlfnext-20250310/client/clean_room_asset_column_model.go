// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomAssetColumn interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *CleanRoomAssetColumn
	GetName() *string
	SetType(v string) *CleanRoomAssetColumn
	GetType() *string
}

type CleanRoomAssetColumn struct {
	// 源表中的字段名称。
	//
	// example:
	//
	// user_id
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 源表字段的数据类型字符串（例如 STRING、BIGINT、INT、DOUBLE 等）。
	//
	// example:
	//
	// STRING
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CleanRoomAssetColumn) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomAssetColumn) GoString() string {
	return s.String()
}

func (s *CleanRoomAssetColumn) GetName() *string {
	return s.Name
}

func (s *CleanRoomAssetColumn) GetType() *string {
	return s.Type
}

func (s *CleanRoomAssetColumn) SetName(v string) *CleanRoomAssetColumn {
	s.Name = &v
	return s
}

func (s *CleanRoomAssetColumn) SetType(v string) *CleanRoomAssetColumn {
	s.Type = &v
	return s
}

func (s *CleanRoomAssetColumn) Validate() error {
	return dara.Validate(s)
}

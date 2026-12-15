// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDataConnectorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataConnectorId(v string) *DeleteDataConnectorRequest
	GetDataConnectorId() *string
	SetLang(v string) *DeleteDataConnectorRequest
	GetLang() *string
	SetRegionId(v string) *DeleteDataConnectorRequest
	GetRegionId() *string
	SetRoleFor(v int64) *DeleteDataConnectorRequest
	GetRoleFor() *int64
}

type DeleteDataConnectorRequest struct {
	// The ID of the collector to delete.
	//
	// This parameter is required.
	//
	// example:
	//
	// dc-07423146****
	DataConnectorId *string `json:"DataConnectorId,omitempty" xml:"DataConnectorId,omitempty"`
	// The display language of the returned content. zh indicates Chinese, and en indicates English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The user ID from the member perspective.
	//
	// example:
	//
	// 173326****
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
}

func (s DeleteDataConnectorRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteDataConnectorRequest) GoString() string {
	return s.String()
}

func (s *DeleteDataConnectorRequest) GetDataConnectorId() *string {
	return s.DataConnectorId
}

func (s *DeleteDataConnectorRequest) GetLang() *string {
	return s.Lang
}

func (s *DeleteDataConnectorRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteDataConnectorRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *DeleteDataConnectorRequest) SetDataConnectorId(v string) *DeleteDataConnectorRequest {
	s.DataConnectorId = &v
	return s
}

func (s *DeleteDataConnectorRequest) SetLang(v string) *DeleteDataConnectorRequest {
	s.Lang = &v
	return s
}

func (s *DeleteDataConnectorRequest) SetRegionId(v string) *DeleteDataConnectorRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteDataConnectorRequest) SetRoleFor(v int64) *DeleteDataConnectorRequest {
	s.RoleFor = &v
	return s
}

func (s *DeleteDataConnectorRequest) Validate() error {
	return dara.Validate(s)
}

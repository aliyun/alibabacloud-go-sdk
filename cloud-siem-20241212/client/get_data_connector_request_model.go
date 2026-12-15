// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDataConnectorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataConnectorId(v string) *GetDataConnectorRequest
	GetDataConnectorId() *string
	SetDataConnectorName(v string) *GetDataConnectorRequest
	GetDataConnectorName() *string
	SetLang(v string) *GetDataConnectorRequest
	GetLang() *string
	SetRegionId(v string) *GetDataConnectorRequest
	GetRegionId() *string
	SetRoleFor(v int64) *GetDataConnectorRequest
	GetRoleFor() *int64
}

type GetDataConnectorRequest struct {
	// The ID of the data connector.
	//
	// example:
	//
	// dc-d77aa32c703070bf707157bccbc115f1
	DataConnectorId *string `json:"DataConnectorId,omitempty" xml:"DataConnectorId,omitempty"`
	// The name of the data connector.
	//
	// example:
	//
	// SAS-CTDR-2026070210****
	DataConnectorName *string `json:"DataConnectorName,omitempty" xml:"DataConnectorName,omitempty"`
	// The language of the returned message. Valid values:
	//
	// - **zh*	- (default): Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The region where the data management center for threat analysis is located. Select the region of the management center based on the region where your assets are located. Valid values:
	//
	// - cn-hangzhou: Select this value if your assets are located in the Chinese mainland or Hong Kong (China).
	//
	// - ap-southeast-1: Select this value if your assets are located outside China.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the user whose perspective the administrator switches to.
	//
	// example:
	//
	// 113091674488****
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
}

func (s GetDataConnectorRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDataConnectorRequest) GoString() string {
	return s.String()
}

func (s *GetDataConnectorRequest) GetDataConnectorId() *string {
	return s.DataConnectorId
}

func (s *GetDataConnectorRequest) GetDataConnectorName() *string {
	return s.DataConnectorName
}

func (s *GetDataConnectorRequest) GetLang() *string {
	return s.Lang
}

func (s *GetDataConnectorRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetDataConnectorRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *GetDataConnectorRequest) SetDataConnectorId(v string) *GetDataConnectorRequest {
	s.DataConnectorId = &v
	return s
}

func (s *GetDataConnectorRequest) SetDataConnectorName(v string) *GetDataConnectorRequest {
	s.DataConnectorName = &v
	return s
}

func (s *GetDataConnectorRequest) SetLang(v string) *GetDataConnectorRequest {
	s.Lang = &v
	return s
}

func (s *GetDataConnectorRequest) SetRegionId(v string) *GetDataConnectorRequest {
	s.RegionId = &v
	return s
}

func (s *GetDataConnectorRequest) SetRoleFor(v int64) *GetDataConnectorRequest {
	s.RoleFor = &v
	return s
}

func (s *GetDataConnectorRequest) Validate() error {
	return dara.Validate(s)
}

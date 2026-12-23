// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iJuiceMeta interface {
	dara.Model
	String() string
	GoString() string
	SetCatalogId(v string) *JuiceMeta
	GetCatalogId() *string
	SetComment(v string) *JuiceMeta
	GetComment() *string
	SetCreatedAt(v int64) *JuiceMeta
	GetCreatedAt() *int64
	SetLocation(v string) *JuiceMeta
	GetLocation() *string
	SetMetaAddress(v string) *JuiceMeta
	GetMetaAddress() *string
	SetName(v string) *JuiceMeta
	GetName() *string
	SetStatus(v string) *JuiceMeta
	GetStatus() *string
	SetVpcId(v string) *JuiceMeta
	GetVpcId() *string
	SetVswitchId(v string) *JuiceMeta
	GetVswitchId() *string
	SetZoneId(v string) *JuiceMeta
	GetZoneId() *string
}

type JuiceMeta struct {
	// example:
	//
	// clg-paimon-0123456789abcdef0123456789abcdef
	CatalogId *string `json:"catalogId,omitempty" xml:"catalogId,omitempty"`
	// example:
	//
	// shared training data
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// example:
	//
	// 1704067200000
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// example:
	//
	// oss://example-bucket/db-0123.db/obj_tbl-0123
	Location *string `json:"location,omitempty" xml:"location,omitempty"`
	// example:
	//
	// dlf://example.com:12345/example-volume
	MetaAddress *string `json:"metaAddress,omitempty" xml:"metaAddress,omitempty"`
	// example:
	//
	// fs1
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// example:
	//
	// RUNNING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// example:
	//
	// vpc-bp1example
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
	// example:
	//
	// vsw-bp1example
	VswitchId *string `json:"vswitchId,omitempty" xml:"vswitchId,omitempty"`
	// example:
	//
	// cn-hangzhou-j
	ZoneId *string `json:"zoneId,omitempty" xml:"zoneId,omitempty"`
}

func (s JuiceMeta) String() string {
	return dara.Prettify(s)
}

func (s JuiceMeta) GoString() string {
	return s.String()
}

func (s *JuiceMeta) GetCatalogId() *string {
	return s.CatalogId
}

func (s *JuiceMeta) GetComment() *string {
	return s.Comment
}

func (s *JuiceMeta) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *JuiceMeta) GetLocation() *string {
	return s.Location
}

func (s *JuiceMeta) GetMetaAddress() *string {
	return s.MetaAddress
}

func (s *JuiceMeta) GetName() *string {
	return s.Name
}

func (s *JuiceMeta) GetStatus() *string {
	return s.Status
}

func (s *JuiceMeta) GetVpcId() *string {
	return s.VpcId
}

func (s *JuiceMeta) GetVswitchId() *string {
	return s.VswitchId
}

func (s *JuiceMeta) GetZoneId() *string {
	return s.ZoneId
}

func (s *JuiceMeta) SetCatalogId(v string) *JuiceMeta {
	s.CatalogId = &v
	return s
}

func (s *JuiceMeta) SetComment(v string) *JuiceMeta {
	s.Comment = &v
	return s
}

func (s *JuiceMeta) SetCreatedAt(v int64) *JuiceMeta {
	s.CreatedAt = &v
	return s
}

func (s *JuiceMeta) SetLocation(v string) *JuiceMeta {
	s.Location = &v
	return s
}

func (s *JuiceMeta) SetMetaAddress(v string) *JuiceMeta {
	s.MetaAddress = &v
	return s
}

func (s *JuiceMeta) SetName(v string) *JuiceMeta {
	s.Name = &v
	return s
}

func (s *JuiceMeta) SetStatus(v string) *JuiceMeta {
	s.Status = &v
	return s
}

func (s *JuiceMeta) SetVpcId(v string) *JuiceMeta {
	s.VpcId = &v
	return s
}

func (s *JuiceMeta) SetVswitchId(v string) *JuiceMeta {
	s.VswitchId = &v
	return s
}

func (s *JuiceMeta) SetZoneId(v string) *JuiceMeta {
	s.ZoneId = &v
	return s
}

func (s *JuiceMeta) Validate() error {
	return dara.Validate(s)
}

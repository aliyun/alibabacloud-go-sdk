// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLangfuseInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClickHouseInstanceId(v string) *CreateLangfuseInstanceRequest
	GetClickHouseInstanceId() *string
	SetClickHouseInstanceType(v string) *CreateLangfuseInstanceRequest
	GetClickHouseInstanceType() *string
	SetClientToken(v string) *CreateLangfuseInstanceRequest
	GetClientToken() *string
	SetMultiZone(v []*CreateLangfuseInstanceRequestMultiZone) *CreateLangfuseInstanceRequest
	GetMultiZone() []*CreateLangfuseInstanceRequestMultiZone
	SetRegionId(v string) *CreateLangfuseInstanceRequest
	GetRegionId() *string
}

type CreateLangfuseInstanceRequest struct {
	// The ID of the ApsaraDB for ClickHouse instance. Both ApsaraDB for ClickHouse Community Edition and Enterprise Edition are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// cc-****
	ClickHouseInstanceId *string `json:"ClickHouseInstanceId,omitempty" xml:"ClickHouseInstanceId,omitempty"`
	// The type of the ApsaraDB for ClickHouse instance. Both ApsaraDB for ClickHouse Community Edition and Enterprise Edition are supported.
	//
	// example:
	//
	// enterprise
	ClickHouseInstanceType *string `json:"ClickHouseInstanceType,omitempty" xml:"ClickHouseInstanceType,omitempty"`
	// The idempotence parameter.
	//
	// example:
	//
	// E3872AD5-EC4A-45F8-B445-F*******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// 可选。显式传入时使用完整列表，未传时继承源ClickHouse实例拓扑。支持1至3个不同可用区，每区恰好一个交换机。所有交换机必须属于源ClickHouse实例的VPC及指定可用区，允许与源实例跨可用区。
	MultiZone []*CreateLangfuseInstanceRequestMultiZone `json:"MultiZone,omitempty" xml:"MultiZone,omitempty" type:"Repeated"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s CreateLangfuseInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLangfuseInstanceRequest) GoString() string {
	return s.String()
}

func (s *CreateLangfuseInstanceRequest) GetClickHouseInstanceId() *string {
	return s.ClickHouseInstanceId
}

func (s *CreateLangfuseInstanceRequest) GetClickHouseInstanceType() *string {
	return s.ClickHouseInstanceType
}

func (s *CreateLangfuseInstanceRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateLangfuseInstanceRequest) GetMultiZone() []*CreateLangfuseInstanceRequestMultiZone {
	return s.MultiZone
}

func (s *CreateLangfuseInstanceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateLangfuseInstanceRequest) SetClickHouseInstanceId(v string) *CreateLangfuseInstanceRequest {
	s.ClickHouseInstanceId = &v
	return s
}

func (s *CreateLangfuseInstanceRequest) SetClickHouseInstanceType(v string) *CreateLangfuseInstanceRequest {
	s.ClickHouseInstanceType = &v
	return s
}

func (s *CreateLangfuseInstanceRequest) SetClientToken(v string) *CreateLangfuseInstanceRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateLangfuseInstanceRequest) SetMultiZone(v []*CreateLangfuseInstanceRequestMultiZone) *CreateLangfuseInstanceRequest {
	s.MultiZone = v
	return s
}

func (s *CreateLangfuseInstanceRequest) SetRegionId(v string) *CreateLangfuseInstanceRequest {
	s.RegionId = &v
	return s
}

func (s *CreateLangfuseInstanceRequest) Validate() error {
	if s.MultiZone != nil {
		for _, item := range s.MultiZone {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateLangfuseInstanceRequestMultiZone struct {
	// 该可用区的交换机ID列表，仅支持一个交换机；交换机必须属于源ClickHouse实例的VPC及指定可用区。
	//
	// example:
	//
	// ["vsw-bp17twg9b01cjz4nw2uyh"]
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
	// example:
	//
	// cn-hangzhou-h
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s CreateLangfuseInstanceRequestMultiZone) String() string {
	return dara.Prettify(s)
}

func (s CreateLangfuseInstanceRequestMultiZone) GoString() string {
	return s.String()
}

func (s *CreateLangfuseInstanceRequestMultiZone) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *CreateLangfuseInstanceRequestMultiZone) GetZoneId() *string {
	return s.ZoneId
}

func (s *CreateLangfuseInstanceRequestMultiZone) SetVSwitchIds(v []*string) *CreateLangfuseInstanceRequestMultiZone {
	s.VSwitchIds = v
	return s
}

func (s *CreateLangfuseInstanceRequestMultiZone) SetZoneId(v string) *CreateLangfuseInstanceRequestMultiZone {
	s.ZoneId = &v
	return s
}

func (s *CreateLangfuseInstanceRequestMultiZone) Validate() error {
	return dara.Validate(s)
}

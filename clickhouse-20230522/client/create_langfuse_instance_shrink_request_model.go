// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLangfuseInstanceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClickHouseInstanceId(v string) *CreateLangfuseInstanceShrinkRequest
	GetClickHouseInstanceId() *string
	SetClickHouseInstanceType(v string) *CreateLangfuseInstanceShrinkRequest
	GetClickHouseInstanceType() *string
	SetClientToken(v string) *CreateLangfuseInstanceShrinkRequest
	GetClientToken() *string
	SetMultiZoneShrink(v string) *CreateLangfuseInstanceShrinkRequest
	GetMultiZoneShrink() *string
	SetRegionId(v string) *CreateLangfuseInstanceShrinkRequest
	GetRegionId() *string
}

type CreateLangfuseInstanceShrinkRequest struct {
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
	MultiZoneShrink *string `json:"MultiZone,omitempty" xml:"MultiZone,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s CreateLangfuseInstanceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLangfuseInstanceShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateLangfuseInstanceShrinkRequest) GetClickHouseInstanceId() *string {
	return s.ClickHouseInstanceId
}

func (s *CreateLangfuseInstanceShrinkRequest) GetClickHouseInstanceType() *string {
	return s.ClickHouseInstanceType
}

func (s *CreateLangfuseInstanceShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateLangfuseInstanceShrinkRequest) GetMultiZoneShrink() *string {
	return s.MultiZoneShrink
}

func (s *CreateLangfuseInstanceShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateLangfuseInstanceShrinkRequest) SetClickHouseInstanceId(v string) *CreateLangfuseInstanceShrinkRequest {
	s.ClickHouseInstanceId = &v
	return s
}

func (s *CreateLangfuseInstanceShrinkRequest) SetClickHouseInstanceType(v string) *CreateLangfuseInstanceShrinkRequest {
	s.ClickHouseInstanceType = &v
	return s
}

func (s *CreateLangfuseInstanceShrinkRequest) SetClientToken(v string) *CreateLangfuseInstanceShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateLangfuseInstanceShrinkRequest) SetMultiZoneShrink(v string) *CreateLangfuseInstanceShrinkRequest {
	s.MultiZoneShrink = &v
	return s
}

func (s *CreateLangfuseInstanceShrinkRequest) SetRegionId(v string) *CreateLangfuseInstanceShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *CreateLangfuseInstanceShrinkRequest) Validate() error {
	return dara.Validate(s)
}

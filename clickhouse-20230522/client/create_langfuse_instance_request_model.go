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
	SetRegionId(v string) *CreateLangfuseInstanceRequest
	GetRegionId() *string
}

type CreateLangfuseInstanceRequest struct {
	// The ID of the ApsaraDB for ClickHouse instance. Both Community Edition and Enterprise Edition are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// cc-****
	ClickHouseInstanceId *string `json:"ClickHouseInstanceId,omitempty" xml:"ClickHouseInstanceId,omitempty"`
	// The type of the ApsaraDB for ClickHouse instance. Both Community Edition and Enterprise Edition are supported.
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

func (s *CreateLangfuseInstanceRequest) SetRegionId(v string) *CreateLangfuseInstanceRequest {
	s.RegionId = &v
	return s
}

func (s *CreateLangfuseInstanceRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLangfuseSSOSettingsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *DescribeLangfuseSSOSettingsRequest
	GetDBInstanceId() *string
	SetRegionId(v string) *DescribeLangfuseSSOSettingsRequest
	GetRegionId() *string
}

type DescribeLangfuseSSOSettingsRequest struct {
	// The Langfuse instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// lfs-****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeLangfuseSSOSettingsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeLangfuseSSOSettingsRequest) GoString() string {
	return s.String()
}

func (s *DescribeLangfuseSSOSettingsRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeLangfuseSSOSettingsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeLangfuseSSOSettingsRequest) SetDBInstanceId(v string) *DescribeLangfuseSSOSettingsRequest {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsRequest) SetRegionId(v string) *DescribeLangfuseSSOSettingsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeLangfuseSSOSettingsRequest) Validate() error {
	return dara.Validate(s)
}

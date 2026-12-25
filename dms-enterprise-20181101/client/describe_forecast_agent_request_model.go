// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeForecastAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataRegion(v string) *DescribeForecastAgentRequest
	GetDataRegion() *string
	SetInstanceUuid(v string) *DescribeForecastAgentRequest
	GetInstanceUuid() *string
}

type DescribeForecastAgentRequest struct {
	// The region where the data lake resides.
	//
	// example:
	//
	// cn-hangzhou
	DataRegion *string `json:"DataRegion,omitempty" xml:"DataRegion,omitempty"`
	// The unique identifier of the database backup client on the destination server.
	//
	// >Call the [DescribeUniBackupDatabase](~~DescribeUniBackupDatabase~~) operation to obtain this parameter.
	//
	// example:
	//
	// j1e98rqubjltx4
	InstanceUuid *string `json:"InstanceUuid,omitempty" xml:"InstanceUuid,omitempty"`
}

func (s DescribeForecastAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeForecastAgentRequest) GoString() string {
	return s.String()
}

func (s *DescribeForecastAgentRequest) GetDataRegion() *string {
	return s.DataRegion
}

func (s *DescribeForecastAgentRequest) GetInstanceUuid() *string {
	return s.InstanceUuid
}

func (s *DescribeForecastAgentRequest) SetDataRegion(v string) *DescribeForecastAgentRequest {
	s.DataRegion = &v
	return s
}

func (s *DescribeForecastAgentRequest) SetInstanceUuid(v string) *DescribeForecastAgentRequest {
	s.InstanceUuid = &v
	return s
}

func (s *DescribeForecastAgentRequest) Validate() error {
	return dara.Validate(s)
}

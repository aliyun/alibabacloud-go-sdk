// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetForecastAgentInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataRegion(v string) *SetForecastAgentInstanceRequest
	GetDataRegion() *string
	SetInstanceUuid(v string) *SetForecastAgentInstanceRequest
	GetInstanceUuid() *string
}

type SetForecastAgentInstanceRequest struct {
	// The region where the data lake resides.
	//
	// example:
	//
	// cn-hangzhou
	DataRegion *string `json:"DataRegion,omitempty" xml:"DataRegion,omitempty"`
	// The unique identifier of the database backup client for the destination server to be restored.
	//
	// >You can call the [DescribeUniBackupDatabase](~~DescribeUniBackupDatabase~~) operation to obtain this parameter.
	//
	// example:
	//
	// v1dhf8mn8i298s
	InstanceUuid *string `json:"InstanceUuid,omitempty" xml:"InstanceUuid,omitempty"`
}

func (s SetForecastAgentInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s SetForecastAgentInstanceRequest) GoString() string {
	return s.String()
}

func (s *SetForecastAgentInstanceRequest) GetDataRegion() *string {
	return s.DataRegion
}

func (s *SetForecastAgentInstanceRequest) GetInstanceUuid() *string {
	return s.InstanceUuid
}

func (s *SetForecastAgentInstanceRequest) SetDataRegion(v string) *SetForecastAgentInstanceRequest {
	s.DataRegion = &v
	return s
}

func (s *SetForecastAgentInstanceRequest) SetInstanceUuid(v string) *SetForecastAgentInstanceRequest {
	s.InstanceUuid = &v
	return s
}

func (s *SetForecastAgentInstanceRequest) Validate() error {
	return dara.Validate(s)
}

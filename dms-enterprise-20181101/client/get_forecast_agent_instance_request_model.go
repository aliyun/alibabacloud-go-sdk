// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetForecastAgentInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDataRegion(v string) *GetForecastAgentInstanceRequest
	GetDataRegion() *string
}

type GetForecastAgentInstanceRequest struct {
	// The region where the data lake resides.
	//
	// example:
	//
	// cn-hangzhou
	DataRegion *string `json:"DataRegion,omitempty" xml:"DataRegion,omitempty"`
}

func (s GetForecastAgentInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s GetForecastAgentInstanceRequest) GoString() string {
	return s.String()
}

func (s *GetForecastAgentInstanceRequest) GetDataRegion() *string {
	return s.DataRegion
}

func (s *GetForecastAgentInstanceRequest) SetDataRegion(v string) *GetForecastAgentInstanceRequest {
	s.DataRegion = &v
	return s
}

func (s *GetForecastAgentInstanceRequest) Validate() error {
	return dara.Validate(s)
}

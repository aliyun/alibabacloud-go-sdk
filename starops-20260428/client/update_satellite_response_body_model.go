// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSatelliteResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateSatelliteResponseBody
	GetRequestId() *string
	SetSatellite(v *UpdateSatelliteResponseBodySatellite) *UpdateSatelliteResponseBody
	GetSatellite() *UpdateSatelliteResponseBodySatellite
}

type UpdateSatelliteResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The updated environment agent, including the binding token.
	Satellite *UpdateSatelliteResponseBodySatellite `json:"satellite,omitempty" xml:"satellite,omitempty" type:"Struct"`
}

func (s UpdateSatelliteResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateSatelliteResponseBody) GetSatellite() *UpdateSatelliteResponseBodySatellite {
	return s.Satellite
}

func (s *UpdateSatelliteResponseBody) SetRequestId(v string) *UpdateSatelliteResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateSatelliteResponseBody) SetSatellite(v *UpdateSatelliteResponseBodySatellite) *UpdateSatelliteResponseBody {
	s.Satellite = v
	return s
}

func (s *UpdateSatelliteResponseBody) Validate() error {
	if s.Satellite != nil {
		if err := s.Satellite.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateSatelliteResponseBodySatellite struct {
	// The creation time in ISO 8601 format (UTC), accurate to the second.
	//
	// example:
	//
	// 2026-10-13T08:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The description of the environment agent. If not set, this field is an empty string.
	//
	// example:
	//
	// Environment agent in the production network
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The ID of the environment agent (Satellite).
	//
	// example:
	//
	// sat-0123456789abcdef
	SatelliteId *string `json:"satelliteId,omitempty" xml:"satelliteId,omitempty"`
	// The name of the environment agent.
	//
	// example:
	//
	// prod-network
	SatelliteName *string `json:"satelliteName,omitempty" xml:"satelliteName,omitempty"`
	// The binding token. The format is st- followed by 32 lowercase hexadecimal characters. This token is used to bind the environment agent to a machine. Possession of this token allows you to bind a machine to this environment agent. Keep it secure. After a machine is unbound, you can use the same token to rebind another machine.
	//
	// example:
	//
	// st-0123456789abcdef0123456789abcdef
	Token *string `json:"token,omitempty" xml:"token,omitempty"`
	// The last update time in ISO 8601 format (UTC), accurate to the second.
	//
	// example:
	//
	// 2026-10-14T09:30:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s UpdateSatelliteResponseBodySatellite) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteResponseBodySatellite) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteResponseBodySatellite) GetCreateTime() *string {
	return s.CreateTime
}

func (s *UpdateSatelliteResponseBodySatellite) GetDescription() *string {
	return s.Description
}

func (s *UpdateSatelliteResponseBodySatellite) GetSatelliteId() *string {
	return s.SatelliteId
}

func (s *UpdateSatelliteResponseBodySatellite) GetSatelliteName() *string {
	return s.SatelliteName
}

func (s *UpdateSatelliteResponseBodySatellite) GetToken() *string {
	return s.Token
}

func (s *UpdateSatelliteResponseBodySatellite) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *UpdateSatelliteResponseBodySatellite) SetCreateTime(v string) *UpdateSatelliteResponseBodySatellite {
	s.CreateTime = &v
	return s
}

func (s *UpdateSatelliteResponseBodySatellite) SetDescription(v string) *UpdateSatelliteResponseBodySatellite {
	s.Description = &v
	return s
}

func (s *UpdateSatelliteResponseBodySatellite) SetSatelliteId(v string) *UpdateSatelliteResponseBodySatellite {
	s.SatelliteId = &v
	return s
}

func (s *UpdateSatelliteResponseBodySatellite) SetSatelliteName(v string) *UpdateSatelliteResponseBodySatellite {
	s.SatelliteName = &v
	return s
}

func (s *UpdateSatelliteResponseBodySatellite) SetToken(v string) *UpdateSatelliteResponseBodySatellite {
	s.Token = &v
	return s
}

func (s *UpdateSatelliteResponseBodySatellite) SetUpdateTime(v string) *UpdateSatelliteResponseBodySatellite {
	s.UpdateTime = &v
	return s
}

func (s *UpdateSatelliteResponseBodySatellite) Validate() error {
	return dara.Validate(s)
}

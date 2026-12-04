// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSatelliteResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateSatelliteResponseBody
	GetRequestId() *string
	SetSatellite(v *CreateSatelliteResponseBodySatellite) *CreateSatelliteResponseBody
	GetSatellite() *CreateSatelliteResponseBodySatellite
}

type CreateSatelliteResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The newly created environment agent, which includes the binding token.
	Satellite *CreateSatelliteResponseBodySatellite `json:"satellite,omitempty" xml:"satellite,omitempty" type:"Struct"`
}

func (s CreateSatelliteResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSatelliteResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateSatelliteResponseBody) GetSatellite() *CreateSatelliteResponseBodySatellite {
	return s.Satellite
}

func (s *CreateSatelliteResponseBody) SetRequestId(v string) *CreateSatelliteResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateSatelliteResponseBody) SetSatellite(v *CreateSatelliteResponseBodySatellite) *CreateSatelliteResponseBody {
	s.Satellite = v
	return s
}

func (s *CreateSatelliteResponseBody) Validate() error {
	if s.Satellite != nil {
		if err := s.Satellite.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateSatelliteResponseBodySatellite struct {
	// The creation time in ISO 8601 format (UTC), accurate to the second.
	//
	// example:
	//
	// 2026-10-13T08:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The description of the environment agent. If not set, this value is an empty string.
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
	// The binding token, in the format of st- followed by 32 lowercase hexadecimal characters. It is used to bind a machine to the environment agent. Keep this token secure because anyone with the token can bind a machine to this environment agent. After a machine is unbound, you can use the same token to bind a different machine.
	//
	// example:
	//
	// st-0123456789abcdef0123456789abcdef
	Token *string `json:"token,omitempty" xml:"token,omitempty"`
	// The last update time in ISO 8601 format (UTC), accurate to the second.
	//
	// example:
	//
	// 2026-10-13T08:00:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s CreateSatelliteResponseBodySatellite) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteResponseBodySatellite) GoString() string {
	return s.String()
}

func (s *CreateSatelliteResponseBodySatellite) GetCreateTime() *string {
	return s.CreateTime
}

func (s *CreateSatelliteResponseBodySatellite) GetDescription() *string {
	return s.Description
}

func (s *CreateSatelliteResponseBodySatellite) GetSatelliteId() *string {
	return s.SatelliteId
}

func (s *CreateSatelliteResponseBodySatellite) GetSatelliteName() *string {
	return s.SatelliteName
}

func (s *CreateSatelliteResponseBodySatellite) GetToken() *string {
	return s.Token
}

func (s *CreateSatelliteResponseBodySatellite) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *CreateSatelliteResponseBodySatellite) SetCreateTime(v string) *CreateSatelliteResponseBodySatellite {
	s.CreateTime = &v
	return s
}

func (s *CreateSatelliteResponseBodySatellite) SetDescription(v string) *CreateSatelliteResponseBodySatellite {
	s.Description = &v
	return s
}

func (s *CreateSatelliteResponseBodySatellite) SetSatelliteId(v string) *CreateSatelliteResponseBodySatellite {
	s.SatelliteId = &v
	return s
}

func (s *CreateSatelliteResponseBodySatellite) SetSatelliteName(v string) *CreateSatelliteResponseBodySatellite {
	s.SatelliteName = &v
	return s
}

func (s *CreateSatelliteResponseBodySatellite) SetToken(v string) *CreateSatelliteResponseBodySatellite {
	s.Token = &v
	return s
}

func (s *CreateSatelliteResponseBodySatellite) SetUpdateTime(v string) *CreateSatelliteResponseBodySatellite {
	s.UpdateTime = &v
	return s
}

func (s *CreateSatelliteResponseBodySatellite) Validate() error {
	return dara.Validate(s)
}

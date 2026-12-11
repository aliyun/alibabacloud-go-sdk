// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSatelliteResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GetSatelliteResponseBody
	GetRequestId() *string
	SetSatellite(v *GetSatelliteResponseBodySatellite) *GetSatelliteResponseBody
	GetSatellite() *GetSatelliteResponseBodySatellite
}

type GetSatelliteResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The detailed information about the environment agent, including the binding token.
	Satellite *GetSatelliteResponseBodySatellite `json:"satellite,omitempty" xml:"satellite,omitempty" type:"Struct"`
}

func (s GetSatelliteResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteResponseBody) GoString() string {
	return s.String()
}

func (s *GetSatelliteResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSatelliteResponseBody) GetSatellite() *GetSatelliteResponseBodySatellite {
	return s.Satellite
}

func (s *GetSatelliteResponseBody) SetRequestId(v string) *GetSatelliteResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSatelliteResponseBody) SetSatellite(v *GetSatelliteResponseBodySatellite) *GetSatelliteResponseBody {
	s.Satellite = v
	return s
}

func (s *GetSatelliteResponseBody) Validate() error {
	if s.Satellite != nil {
		if err := s.Satellite.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSatelliteResponseBodySatellite struct {
	// The creation time. The time is in ISO 8601 format (UTC) and accurate to seconds.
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
	// The binding token. The token is in the format of st- followed by 32 lowercase hexadecimal characters. It is used to bind an environment agent to a machine. Anyone with this token can bind a machine to this environment agent, so keep it secure. After a machine is unbound, you can use the same token to bind a new machine.
	//
	// example:
	//
	// st-0123456789abcdef0123456789abcdef
	Token *string `json:"token,omitempty" xml:"token,omitempty"`
	// The last update time. The time is in ISO 8601 format (UTC) and accurate to seconds.
	//
	// example:
	//
	// 2026-10-13T08:00:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s GetSatelliteResponseBodySatellite) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteResponseBodySatellite) GoString() string {
	return s.String()
}

func (s *GetSatelliteResponseBodySatellite) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetSatelliteResponseBodySatellite) GetDescription() *string {
	return s.Description
}

func (s *GetSatelliteResponseBodySatellite) GetSatelliteId() *string {
	return s.SatelliteId
}

func (s *GetSatelliteResponseBodySatellite) GetSatelliteName() *string {
	return s.SatelliteName
}

func (s *GetSatelliteResponseBodySatellite) GetToken() *string {
	return s.Token
}

func (s *GetSatelliteResponseBodySatellite) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *GetSatelliteResponseBodySatellite) SetCreateTime(v string) *GetSatelliteResponseBodySatellite {
	s.CreateTime = &v
	return s
}

func (s *GetSatelliteResponseBodySatellite) SetDescription(v string) *GetSatelliteResponseBodySatellite {
	s.Description = &v
	return s
}

func (s *GetSatelliteResponseBodySatellite) SetSatelliteId(v string) *GetSatelliteResponseBodySatellite {
	s.SatelliteId = &v
	return s
}

func (s *GetSatelliteResponseBodySatellite) SetSatelliteName(v string) *GetSatelliteResponseBodySatellite {
	s.SatelliteName = &v
	return s
}

func (s *GetSatelliteResponseBodySatellite) SetToken(v string) *GetSatelliteResponseBodySatellite {
	s.Token = &v
	return s
}

func (s *GetSatelliteResponseBodySatellite) SetUpdateTime(v string) *GetSatelliteResponseBodySatellite {
	s.UpdateTime = &v
	return s
}

func (s *GetSatelliteResponseBodySatellite) Validate() error {
	return dara.Validate(s)
}

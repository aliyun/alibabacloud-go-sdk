// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSatelliteRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *UpdateSatelliteRequest
	GetDescription() *string
	SetSatelliteName(v string) *UpdateSatelliteRequest
	GetSatelliteName() *string
}

type UpdateSatelliteRequest struct {
	// The new description. If this parameter is not passed, the original value is retained. If an empty string is passed, the description is cleared. It cannot exceed 1,024 bytes in size and does not support 4-byte characters such as emojis.
	//
	// example:
	//
	// Environment agent in the production network
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The new name of the environment agent. If this parameter is not passed, the original value is retained. If this parameter is passed, it cannot be empty or contain only whitespace characters, cannot exceed 256 bytes in size, and does not support 4-byte characters such as emojis.
	//
	// example:
	//
	// prod-network
	SatelliteName *string `json:"satelliteName,omitempty" xml:"satelliteName,omitempty"`
}

func (s UpdateSatelliteRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteRequest) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateSatelliteRequest) GetSatelliteName() *string {
	return s.SatelliteName
}

func (s *UpdateSatelliteRequest) SetDescription(v string) *UpdateSatelliteRequest {
	s.Description = &v
	return s
}

func (s *UpdateSatelliteRequest) SetSatelliteName(v string) *UpdateSatelliteRequest {
	s.SatelliteName = &v
	return s
}

func (s *UpdateSatelliteRequest) Validate() error {
	return dara.Validate(s)
}

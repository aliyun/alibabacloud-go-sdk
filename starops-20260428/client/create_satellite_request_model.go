// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSatelliteRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateSatelliteRequest
	GetDescription() *string
	SetSatelliteName(v string) *CreateSatelliteRequest
	GetSatelliteName() *string
}

type CreateSatelliteRequest struct {
	// The description of the environment agent. It cannot exceed 1,024 bytes in length and does not support 4-byte characters such as emojis. Default value: an empty string.
	//
	// example:
	//
	// Environment agent in the production network
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The name of the environment agent. It cannot be empty or contain only whitespace characters. It cannot exceed 256 bytes in length and does not support 4-byte characters such as emojis.
	//
	// This parameter is required.
	//
	// example:
	//
	// prod-network
	SatelliteName *string `json:"satelliteName,omitempty" xml:"satelliteName,omitempty"`
}

func (s CreateSatelliteRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteRequest) GoString() string {
	return s.String()
}

func (s *CreateSatelliteRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateSatelliteRequest) GetSatelliteName() *string {
	return s.SatelliteName
}

func (s *CreateSatelliteRequest) SetDescription(v string) *CreateSatelliteRequest {
	s.Description = &v
	return s
}

func (s *CreateSatelliteRequest) SetSatelliteName(v string) *CreateSatelliteRequest {
	s.SatelliteName = &v
	return s
}

func (s *CreateSatelliteRequest) Validate() error {
	return dara.Validate(s)
}

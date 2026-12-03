// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetLocationInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLocationInfo(v string) *SetLocationInfoRequest
	GetLocationInfo() *string
	SetSerialNumber(v string) *SetLocationInfoRequest
	GetSerialNumber() *string
}

type SetLocationInfoRequest struct {
	// The location remark set for the terminal.
	//
	// example:
	//
	// Hangzhou
	LocationInfo *string `json:"LocationInfo,omitempty" xml:"LocationInfo,omitempty"`
	// The serial number of the hardware terminal for which to set the location remark.
	//
	// example:
	//
	// ODN49YQCPQYC****
	SerialNumber *string `json:"SerialNumber,omitempty" xml:"SerialNumber,omitempty"`
}

func (s SetLocationInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s SetLocationInfoRequest) GoString() string {
	return s.String()
}

func (s *SetLocationInfoRequest) GetLocationInfo() *string {
	return s.LocationInfo
}

func (s *SetLocationInfoRequest) GetSerialNumber() *string {
	return s.SerialNumber
}

func (s *SetLocationInfoRequest) SetLocationInfo(v string) *SetLocationInfoRequest {
	s.LocationInfo = &v
	return s
}

func (s *SetLocationInfoRequest) SetSerialNumber(v string) *SetLocationInfoRequest {
	s.SerialNumber = &v
	return s
}

func (s *SetLocationInfoRequest) Validate() error {
	return dara.Validate(s)
}

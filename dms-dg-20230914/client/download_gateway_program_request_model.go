// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadGatewayProgramRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDgVersion(v string) *DownloadGatewayProgramRequest
	GetDgVersion() *string
	SetUserOS(v string) *DownloadGatewayProgramRequest
	GetUserOS() *string
}

type DownloadGatewayProgramRequest struct {
	// The DG version.
	//
	// example:
	//
	// 3.0
	DgVersion *string `json:"DgVersion,omitempty" xml:"DgVersion,omitempty"`
	// The operating system of the user.
	//
	// example:
	//
	// LINUX
	UserOS *string `json:"UserOS,omitempty" xml:"UserOS,omitempty"`
}

func (s DownloadGatewayProgramRequest) String() string {
	return dara.Prettify(s)
}

func (s DownloadGatewayProgramRequest) GoString() string {
	return s.String()
}

func (s *DownloadGatewayProgramRequest) GetDgVersion() *string {
	return s.DgVersion
}

func (s *DownloadGatewayProgramRequest) GetUserOS() *string {
	return s.UserOS
}

func (s *DownloadGatewayProgramRequest) SetDgVersion(v string) *DownloadGatewayProgramRequest {
	s.DgVersion = &v
	return s
}

func (s *DownloadGatewayProgramRequest) SetUserOS(v string) *DownloadGatewayProgramRequest {
	s.UserOS = &v
	return s
}

func (s *DownloadGatewayProgramRequest) Validate() error {
	return dara.Validate(s)
}

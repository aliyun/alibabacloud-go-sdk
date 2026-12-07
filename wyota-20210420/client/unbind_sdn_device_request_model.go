// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnbindSdnDeviceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetUuid(v string) *UnbindSdnDeviceRequest
	GetUuid() *string
}

type UnbindSdnDeviceRequest struct {
	// The device identifier.
	//
	// example:
	//
	// 04873D3898B51A7DF2455C1E1DC9****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s UnbindSdnDeviceRequest) String() string {
	return dara.Prettify(s)
}

func (s UnbindSdnDeviceRequest) GoString() string {
	return s.String()
}

func (s *UnbindSdnDeviceRequest) GetUuid() *string {
	return s.Uuid
}

func (s *UnbindSdnDeviceRequest) SetUuid(v string) *UnbindSdnDeviceRequest {
	s.Uuid = &v
	return s
}

func (s *UnbindSdnDeviceRequest) Validate() error {
	return dara.Validate(s)
}

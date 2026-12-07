// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIpGeolocationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientType(v int32) *ListIpGeolocationRequest
	GetClientType() *int32
	SetMainBizType(v string) *ListIpGeolocationRequest
	GetMainBizType() *string
}

type ListIpGeolocationRequest struct {
	// The device type. Valid values: 0: Hardware terminal. 1: Software terminal.
	//
	// example:
	//
	// 0
	ClientType *int32 `json:"ClientType,omitempty" xml:"ClientType,omitempty"`
	// The main business type.
	//
	// example:
	//
	// enterprise
	MainBizType *string `json:"MainBizType,omitempty" xml:"MainBizType,omitempty"`
}

func (s ListIpGeolocationRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIpGeolocationRequest) GoString() string {
	return s.String()
}

func (s *ListIpGeolocationRequest) GetClientType() *int32 {
	return s.ClientType
}

func (s *ListIpGeolocationRequest) GetMainBizType() *string {
	return s.MainBizType
}

func (s *ListIpGeolocationRequest) SetClientType(v int32) *ListIpGeolocationRequest {
	s.ClientType = &v
	return s
}

func (s *ListIpGeolocationRequest) SetMainBizType(v string) *ListIpGeolocationRequest {
	s.MainBizType = &v
	return s
}

func (s *ListIpGeolocationRequest) Validate() error {
	return dara.Validate(s)
}

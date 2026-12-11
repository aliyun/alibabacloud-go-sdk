// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSatelliteExtensionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetConfigRevision(v int64) *DeleteSatelliteExtensionResponseBody
	GetConfigRevision() *int64
	SetRequestId(v string) *DeleteSatelliteExtensionResponseBody
	GetRequestId() *string
}

type DeleteSatelliteExtensionResponseBody struct {
	// The version of the extension configuration after the deletion.
	//
	// example:
	//
	// 9
	ConfigRevision *int64 `json:"configRevision,omitempty" xml:"configRevision,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteSatelliteExtensionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteSatelliteExtensionResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteSatelliteExtensionResponseBody) GetConfigRevision() *int64 {
	return s.ConfigRevision
}

func (s *DeleteSatelliteExtensionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteSatelliteExtensionResponseBody) SetConfigRevision(v int64) *DeleteSatelliteExtensionResponseBody {
	s.ConfigRevision = &v
	return s
}

func (s *DeleteSatelliteExtensionResponseBody) SetRequestId(v string) *DeleteSatelliteExtensionResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteSatelliteExtensionResponseBody) Validate() error {
	return dara.Validate(s)
}

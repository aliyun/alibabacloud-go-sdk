// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRecheckSatelliteExtensionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetConfigRevision(v int64) *RecheckSatelliteExtensionResponseBody
	GetConfigRevision() *int64
	SetRequestId(v string) *RecheckSatelliteExtensionResponseBody
	GetRequestId() *string
}

type RecheckSatelliteExtensionResponseBody struct {
	// The extension configuration version after the recheck request is written. You can poll GetSatelliteExtension to check the recheck result. When appliedConfigRevision is greater than or equal to this value and the state.status of the extension is no longer STARTING, the state indicates the result of this recheck. If syncStatus is OFFLINE or NO_MACHINE, the recheck is not executed, and you can stop polling.
	//
	// example:
	//
	// 10
	ConfigRevision *int64 `json:"configRevision,omitempty" xml:"configRevision,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s RecheckSatelliteExtensionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RecheckSatelliteExtensionResponseBody) GoString() string {
	return s.String()
}

func (s *RecheckSatelliteExtensionResponseBody) GetConfigRevision() *int64 {
	return s.ConfigRevision
}

func (s *RecheckSatelliteExtensionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RecheckSatelliteExtensionResponseBody) SetConfigRevision(v int64) *RecheckSatelliteExtensionResponseBody {
	s.ConfigRevision = &v
	return s
}

func (s *RecheckSatelliteExtensionResponseBody) SetRequestId(v string) *RecheckSatelliteExtensionResponseBody {
	s.RequestId = &v
	return s
}

func (s *RecheckSatelliteExtensionResponseBody) Validate() error {
	return dara.Validate(s)
}
